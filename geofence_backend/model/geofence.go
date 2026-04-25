package model

import (
	"geofence_backend/enum"
)

type Geofence struct {
	ID          string          `json:"id"`
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Points      [][]float64     `json:"coordinates"`
	ZoneType    enum.ZoneType   `json:"category"`
	CreatedAt   string	    `json:"created_at"`
}
