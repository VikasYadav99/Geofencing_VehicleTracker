package dto

import "geofence_backend/model"

type ConfigureAlertRequest struct {
	GeofenceID string `json:"geofence_id" binding:"required"`
	VehicleID  string `json:"vehicle_id" binding:"required"`
	EventType  string `json:"event_type" binding:"required"`
}

type ConfigureAlertResponse struct {
	AlertID    string `json:"alert_id"`
	GeofenceID string `json:"geofence_id"`
	VehicleID  string `json:"vehicle_id"`
	EventType  string `json:"event_type"`
	Status     string `json:"status"`
	TimeNS     string `json:"time_ns"`
}

type GetAlertsRequest struct {
	GeofenceID string `form:"geofence_id"`
	VehicleID  string `form:"vehicle_id"`
}

type GetAlertsResponse struct {
	Alerts []model.Alert `json:"alerts"`
	TimeNS string        `json:"time_ns"`
}
