package service

import (
	"fmt"
	"geofence_backend/dto"
	"geofence_backend/model"
	"geofence_backend/repository"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type VehicleLocationService struct {
	Repo *repository.VehicleLocationRepository
}

func (s *VehicleLocationService) CreateVehicleLocationHandler(c *gin.Context) {
	startTime := time.Now()

	var req dto.CreateVehicleLocationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		fmt.Printf("Request Bind Error: %v\n", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Latitude == nil || req.Longitude == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "latitude and longitude are required"})
		return
	}

	vl := model.VehicleLocation{
		VehicleID: req.VehicleID,
		Latitude:  *req.Latitude,
		Longitude: *req.Longitude,
		Timestamp: req.Timestamp,
	}

	err := s.Repo.Save(&vl)
	if err != nil {
		fmt.Printf("Vehicle Location Save Error: %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save vehicle location"})
		return
	}

	elapsed := time.Since(startTime).Nanoseconds()

	currentGeofences := []model.CurrentGeofence{}
	if geofenceData, ok := vl.CurrentGeofencesID.([]model.CurrentGeofence); ok {
		currentGeofences = geofenceData
	}

	response := dto.CreateVehicleLocationResponse{
		VehicleID:        req.VehicleID,
		LocationUpdated:  true,
		CurrentGeofences: currentGeofences,
		TimeNS:           fmt.Sprintf("%d", elapsed),
	}

	c.JSON(http.StatusCreated, response)
}

func (s *VehicleLocationService) GetVehicleLocationHandler(c *gin.Context) {
	startTime := time.Now()

	vehicleID := c.Param("vehicle_id")
	if vehicleID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "vehicle_id is required"})
		return
	}

	vl, geofences, vehicleNumber, err := s.Repo.Get(vehicleID)
	if err != nil {
		fmt.Printf("Vehicle Location Fetch Error: %v\n", err)
		c.JSON(http.StatusNotFound, gin.H{"error": "Location not found for vehicle"})
		return
	}

	elapsed := time.Since(startTime).Nanoseconds()

	currentLocation := dto.CurrentLocation{
		Latitude:  vl.Latitude,
		Longitude: vl.Longitude,
		Timestamp: vl.Timestamp,
	}

	response := dto.GetVehicleLocationResponse{
		VehicleID:        vehicleID,
		VehicleNumber:    vehicleNumber,
		CurrentLocation:  currentLocation,
		CurrentGeofences: geofences,
		TimeNS:           fmt.Sprintf("%d", elapsed),
	}

	c.JSON(http.StatusOK, response)
}
