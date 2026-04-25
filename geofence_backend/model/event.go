package model

type GeofenceEvent struct {
	EventID      string        `json:"event_id"`
	EventType    string        `json:"event_type"`
	Timestamp    string        `json:"timestamp"`
	Vehicle      EventVehicle  `json:"vehicle"`
	Geofence     EventGeofence `json:"geofence"`
	Location     EventLocation `json:"location"`
	AlertMessage string        `json:"alert_message"`
}

type EventVehicle struct {
	VehicleID     string `json:"vehicle_id"`
	VehicleNumber string `json:"vehicle_number"`
	DriverName    string `json:"driver_name"`
}

type EventGeofence struct {
	GeofenceID   string `json:"geofence_id"`
	GeofenceName string `json:"geofence_name"`
	Category     string `json:"category"`
}

type EventLocation struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}
