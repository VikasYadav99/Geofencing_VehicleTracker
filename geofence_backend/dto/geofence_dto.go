package dto

import "geofence_backend/enum"
import "geofence_backend/model"

type CreateGeofenceRequest struct {
	Name        string         `json:"name" binding:"required"`
	Description string         `json:"description"`
	Coordinates [][]float64    `json:"coordinates" binding:"required"`
	Category    enum.ZoneType `json:"category" binding:"required"`
}

type CreateGeofenceResponse struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Status string `json:"status"`
	TimeNS int64 `json:"time_ns"` // Returning as string for precision in JSON
}

type GetGeofenceRequest struct {
	Category string `form:"category"`
}

// Response DTO
type GetGeofenceResponse struct {
	Geofences []model.Geofence `json:"geofences"`
	TimeNS    string            `json:"time_ns"`
}
