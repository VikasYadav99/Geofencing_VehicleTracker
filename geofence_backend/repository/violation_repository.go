package repository

import (
	"database/sql"
	"fmt"
	"geofence_backend/model"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type ViolationRepository struct {
	db *sql.DB
}

func NewViolationRepository(db *sql.DB) *ViolationRepository {
	ensureRepositorySchema(db)
	return &ViolationRepository{db: db}
}

func (r *ViolationRepository) GetHistory(vehicleID, geofenceID string, startDate, endDate *time.Time, limit int) ([]model.Violation, int, error) {
	conditions := make([]string, 0)
	args := make([]interface{}, 0)

	if normalizedVehicleID, ok := normalizeNumericID(vehicleID); ok {
		args = append(args, normalizedVehicleID)
		conditions = append(conditions, fmt.Sprintf("e.vehicle_id = $%d", len(args)))
	}

	if normalizedGeofenceID, ok := normalizeNumericID(geofenceID); ok {
		args = append(args, normalizedGeofenceID)
		conditions = append(conditions, fmt.Sprintf("e.geofence_id = $%d", len(args)))
	}

	if startDate != nil {
		args = append(args, *startDate)
		conditions = append(conditions, fmt.Sprintf("e.timestamp >= $%d", len(args)))
	}

	if endDate != nil {
		args = append(args, *endDate)
		conditions = append(conditions, fmt.Sprintf("e.timestamp <= $%d", len(args)))
	}

	where := ""
	if len(conditions) > 0 {
		where = " WHERE " + strings.Join(conditions, " AND ")
	}

	countQuery := "SELECT COUNT(*) FROM events e" + where
	var totalCount int
	if err := r.db.QueryRow(countQuery, args...).Scan(&totalCount); err != nil {
		fmt.Printf("Violation count query error: %v\n", err)
		return nil, 0, err
	}

	argsWithLimit := append(args, limit)
	query := `
		SELECT
			e.event_id,
			e.vehicle_id,
			v.vehicle_number,
			e.geofence_id,
			g.name,
			e.event_type,
			e.latitude,
			e.longitude,
			e.timestamp
		FROM events e
		JOIN vehicles v ON v.id = e.vehicle_id
		JOIN geofences g ON g.id = e.geofence_id` + where + `
		ORDER BY e.timestamp DESC, e.event_id DESC
		LIMIT $` + strconv.Itoa(len(argsWithLimit))

	rows, err := r.db.Query(query, argsWithLimit...)
	if err != nil {
		fmt.Printf("Violation history query error: %v\n", err)
		return nil, 0, err
	}
	defer rows.Close()

	violations := make([]model.Violation, 0)
	for rows.Next() {
		var (
			eventID      int
			vehicleIDDB  int
			geofenceIDDB int
			timestamp    time.Time
			violation    model.Violation
		)

		err := rows.Scan(
			&eventID,
			&vehicleIDDB,
			&violation.VehicleNumber,
			&geofenceIDDB,
			&violation.GeofenceName,
			&violation.EventType,
			&violation.Latitude,
			&violation.Longitude,
			&timestamp,
		)
		if err != nil {
			fmt.Printf("Violation row scan error: %v\n", err)
			continue
		}

		violation.ID = fmt.Sprintf("viol_%d", eventID)
		violation.VehicleID = fmt.Sprintf("%d", vehicleIDDB)
		violation.GeofenceID = fmt.Sprintf("%d", geofenceIDDB)
		violation.Timestamp = timestamp.UTC().Format(time.RFC3339)
		violations = append(violations, violation)
	}

	if err := rows.Err(); err != nil {
		fmt.Printf("Violation rows iteration error: %v\n", err)
		return nil, 0, err
	}

	return violations, totalCount, nil
}

func normalizeNumericID(raw string) (int, bool) {
	if strings.TrimSpace(raw) == "" {
		return 0, false
	}
	re := regexp.MustCompile(`\d+`)
	digits := re.FindString(raw)
	if digits == "" {
		return 0, false
	}
	id, err := strconv.Atoi(digits)
	if err != nil {
		return 0, false
	}
	return id, true
}
