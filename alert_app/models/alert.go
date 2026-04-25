package models

import "time"

// AlertRecord represents persisted alert event rows in PostgreSQL.
type AlertRecord struct {
	ID            int64
	EventID       string
	EventType     string
	EventTime     time.Time
	VehicleID     string
	VehicleNumber string
	DriverName    string
	GeofenceID    string
	GeofenceName  string
	Category      string
	Latitude      float64
	Longitude     float64
	Payload       []byte
	CreatedAt     time.Time
}
