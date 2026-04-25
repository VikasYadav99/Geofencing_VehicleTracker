package model

import "geofence_backend/enum"

type Vehicle struct {
	ID            string           `json:"id"`
	VehicleNumber string           `json:"vehicle_number"`
	DriverName    string           `json:"driver_name"`
	VehicleType   enum.VehicleType `json:"vehicle_type"`
	Phone         string           `json:"phone"`
	Status        string           `json:"status"`
	CreatedAt     string           `json:"created_at"`
}