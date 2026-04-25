package model

type VehicleLocation struct {
	ID                   string      `json:"id"`
	VehicleID            string      `json:"vehicle_id"`
	Latitude             float64     `json:"latitude"`
	Longitude            float64     `json:"longitude"`
	CurrentGeofencesID   interface{} `json:"current_geofences_id"`
	Timestamp            string      `json:"timestamp"`
}

type CurrentGeofence struct {
	GeofenceID   string `json:"geofence_id"`
	GeofenceName string `json:"geofence_name"`
	Status       string `json:"status,omitempty"`
	Category     string `json:"category,omitempty"`
}
