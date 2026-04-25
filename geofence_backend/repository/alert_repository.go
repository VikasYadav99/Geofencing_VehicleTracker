package repository

import (
	"database/sql"
	"fmt"
	"geofence_backend/model"
	"regexp"
	"strings"
	"time"
)

type AlertRepository struct {
	db *sql.DB
}

func NewAlertRepository(db *sql.DB) *AlertRepository {
	ensureRepositorySchema(db)
	return &AlertRepository{db: db}
}

func (r *AlertRepository) Save(alert *model.Alert) (string, error) {
	query := `
		INSERT INTO alerts (vehicle_id, geofence_id, event_type, status)
		VALUES ($1, $2, $3, 'active')
		RETURNING alert_id, created_at`

	var id int
	var createdAt time.Time
	err := r.db.QueryRow(query, alert.VehicleID, alert.GeofenceID, alert.EventType).Scan(&id, &createdAt)
	if err != nil {
		fmt.Printf("Alert save error: %v\n", err)
		return "", err
	}

	alert.AlertID = fmt.Sprintf("%d", id)
	alert.Status = "active"
	alert.CreatedAt = createdAt.UTC().Format(time.RFC3339)
	return alert.AlertID, nil
}

func (r *AlertRepository) Get(geofenceID, vehicleID string) ([]model.Alert, error) {
	query := `
		SELECT
			a.alert_id,
			a.geofence_id,
			COALESCE(g.name, ''),
			a.vehicle_id,
			COALESCE(v.vehicle_number, ''),
			a.event_type,
			a.status,
			a.created_at
		FROM alerts a
		LEFT JOIN geofences g
			ON g.id = NULLIF(regexp_replace(a.geofence_id, '[^0-9]', '', 'g'), '')::int
		LEFT JOIN vehicles v
			ON v.id = NULLIF(regexp_replace(a.vehicle_id, '[^0-9]', '', 'g'), '')::int`

	conditions := make([]string, 0)
	args := make([]interface{}, 0)

	if geofenceID != "" {
		args = append(args, geofenceID)
		conditions = append(conditions, fmt.Sprintf("a.geofence_id = $%d", len(args)))
	}
	if vehicleID != "" {
		args = append(args, vehicleID)
		conditions = append(conditions, fmt.Sprintf("a.vehicle_id = $%d", len(args)))
	}

	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}

	query += " ORDER BY a.created_at DESC, a.alert_id DESC"

	rows, err := r.db.Query(query, args...)
	if err != nil {
		fmt.Printf("Alert fetch error: %v\n", err)
		return nil, err
	}
	defer rows.Close()

	alerts := make([]model.Alert, 0)
	for rows.Next() {
		var alert model.Alert
		var createdAt time.Time
		err := rows.Scan(
			&alert.AlertID,
			&alert.GeofenceID,
			&alert.GeofenceName,
			&alert.VehicleID,
			&alert.VehicleNumber,
			&alert.EventType,
			&alert.Status,
			&createdAt,
		)
		if err != nil {
			fmt.Printf("Alert row scan error: %v\n", err)
			continue
		}
		alert.CreatedAt = createdAt.UTC().Format(time.RFC3339)
		alerts = append(alerts, alert)
	}

	if err := rows.Err(); err != nil {
		fmt.Printf("Alert rows iteration error: %v\n", err)
		return nil, err
	}

	return alerts, nil
}

func IsValidAlertEventType(eventType string) bool {
	match, _ := regexp.MatchString(`^(entry|exit|both|enter|leave)$`, strings.ToLower(strings.TrimSpace(eventType)))
	return match
}

func NormalizeAlertEventType(eventType string) string {
	v := strings.ToLower(strings.TrimSpace(eventType))
	switch v {
	case "enter":
		return "entry"
	case "leave":
		return "exit"
	default:
		return v
	}
}
