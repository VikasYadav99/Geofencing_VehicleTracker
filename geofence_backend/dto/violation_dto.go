package dto

import "geofence_backend/model"

type GetViolationsHistoryRequest struct {
	VehicleID  string `form:"vehicle_id"`
	GeofenceID string `form:"geofence_id"`
	StartDate  string `form:"start_date"`
	EndDate    string `form:"end_date"`
	Limit      int    `form:"limit"`
}

type GetViolationsHistoryResponse struct {
	Violations []model.Violation `json:"violations"`
	TotalCount int               `json:"total_count"`
	TimeNS     string            `json:"time_ns"`
}