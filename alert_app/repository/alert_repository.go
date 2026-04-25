package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"alert_app/dto"
)

type AlertRepository struct {
	db *sql.DB
}

func NewAlertRepository(db *sql.DB) *AlertRepository {
	return &AlertRepository{db: db}
}

func (r *AlertRepository) EnsureSchema(ctx context.Context) error {
	query := `
	-- Keep compatibility with existing geofence_backend schema where alerts table already exists.
	CREATE TABLE IF NOT EXISTS alerts (
		alert_id BIGSERIAL PRIMARY KEY,
		vehicle_id TEXT NOT NULL,
		geofence_id TEXT NOT NULL,
		event_type TEXT NOT NULL,
		status TEXT NOT NULL DEFAULT 'active',
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	-- Store full real-time payloads for historical retrieval/replay without changing legacy table shape.
	CREATE TABLE IF NOT EXISTS alert_event_history (
		id BIGSERIAL PRIMARY KEY,
		event_id TEXT UNIQUE NOT NULL,
		alert_id BIGINT REFERENCES alerts(alert_id) ON DELETE SET NULL,
		event_timestamp TIMESTAMPTZ NOT NULL,
		payload JSONB NOT NULL,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE INDEX IF NOT EXISTS idx_alerts_created_at ON alerts(created_at DESC);
	CREATE INDEX IF NOT EXISTS idx_alerts_vehicle_id ON alerts(vehicle_id);
	CREATE INDEX IF NOT EXISTS idx_alerts_geofence_id ON alerts(geofence_id);
	CREATE INDEX IF NOT EXISTS idx_alert_event_history_created_at ON alert_event_history(created_at DESC);
	`

	_, err := r.db.ExecContext(ctx, query)
	return err
}

func (r *AlertRepository) Save(ctx context.Context, event dto.AlertEventMessage) error {
	payload, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("marshal alert event payload: %w", err)
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("start alert save transaction: %w", err)
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	var alertID int64
	insertAlertQuery := `
	INSERT INTO alerts (vehicle_id, geofence_id, event_type, status)
	VALUES ($1, $2, $3, 'active')
	RETURNING alert_id;
	`
	err = tx.QueryRowContext(
		ctx,
		insertAlertQuery,
		event.Vehicle.VehicleID,
		event.Geofence.GeofenceID,
		event.EventType,
	).Scan(&alertID)
	if err != nil {
		return fmt.Errorf("save alert row: %w", err)
	}

	insertHistoryQuery := `
	INSERT INTO alert_event_history (event_id, alert_id, event_timestamp, payload)
	VALUES ($1, $2, $3, $4)
	ON CONFLICT (event_id) DO NOTHING;
	`
	if _, err = tx.ExecContext(ctx, insertHistoryQuery, event.EventID, alertID, event.Timestamp, payload); err != nil {
		return fmt.Errorf("save alert event history: %w", err)
	}

	if err = tx.Commit(); err != nil {
		return fmt.Errorf("commit alert transaction: %w", err)
	}

	return nil
}

func (r *AlertRepository) GetRecentPayloads(ctx context.Context, limit int) ([]json.RawMessage, error) {
	if limit <= 0 {
		return nil, errors.New("limit must be greater than zero")
	}

	query := `
	SELECT payload
	FROM alert_event_history
	ORDER BY created_at DESC
	LIMIT $1;
	`

	rows, err := r.db.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("query recent alerts: %w", err)
	}
	defer rows.Close()

	result := make([]json.RawMessage, 0, limit)
	for rows.Next() {
		var payload []byte
		if scanErr := rows.Scan(&payload); scanErr != nil {
			return nil, fmt.Errorf("scan alert payload: %w", scanErr)
		}
		result = append(result, append([]byte(nil), payload...))
	}

	if rowsErr := rows.Err(); rowsErr != nil {
		return nil, fmt.Errorf("iterate recent alerts: %w", rowsErr)
	}

	return result, nil
}

func (r *AlertRepository) Health(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	return r.db.PingContext(ctx)
}
