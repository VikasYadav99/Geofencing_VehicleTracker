package dto

import "geofence_backend/model"

type CreateVehicleLocationRequest struct {
	VehicleID string   `json:"vehicle_id" binding:"required"`
	Latitude  *float64 `json:"latitude" binding:"required"`
	Longitude *float64 `json:"longitude" binding:"required"`
	Timestamp string   `json:"timestamp" binding:"required"`
}

type CreateVehicleLocationResponse struct {
	VehicleID        string                  `json:"vehicle_id"`
	LocationUpdated  bool                    `json:"location_updated"`
	CurrentGeofences []model.CurrentGeofence `json:"current_geofences"`
	TimeNS           string                  `json:"time_ns"`
}

type CurrentLocation struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Timestamp string  `json:"timestamp"`
}

type GetVehicleLocationResponse struct {
	VehicleID        string                  `json:"vehicle_id"`
	VehicleNumber    string                  `json:"vehicle_number"`
	CurrentLocation  CurrentLocation         `json:"current_location"`
	CurrentGeofences []model.CurrentGeofence `json:"current_geofences"`
	TimeNS           string                  `json:"time_ns"`
}
