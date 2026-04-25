package model

type Alert struct {
	AlertID       string `json:"alert_id"`
	GeofenceID    string `json:"geofence_id"`
	GeofenceName  string `json:"geofence_name,omitempty"`
	VehicleID     string `json:"vehicle_id"`
	VehicleNumber string `json:"vehicle_number,omitempty"`
	EventType     string `json:"event_type"`
	Status        string `json:"status"`
	CreatedAt     string `json:"created_at,omitempty"`
}
