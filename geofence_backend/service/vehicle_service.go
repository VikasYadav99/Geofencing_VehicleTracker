package service

import (
	"fmt"
	"geofence_backend/dto"
	"geofence_backend/enum"
	"geofence_backend/model"
	"geofence_backend/repository"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type VehicleService struct {
	Repo *repository.VehicleRepository
}

func (s *VehicleService) CreateVehicleHandler(c *gin.Context) {
	startTime := time.Now()

	var req dto.CreateVehicleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		fmt.Printf("Request Bind Error: %v\n", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	vType := enum.VehicleType(req.VehicleType)
	if !vType.IsValid() {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":       "invalid vehicle_type",
			"received":    req.VehicleType,
			"valid_types": enum.VehicleTypeValues(),
		})
		return
	}

	newVehicle := model.Vehicle{
		VehicleNumber: req.VehicleNumber,
		DriverName:    req.DriverName,
		VehicleType:   vType,
		Phone:         req.Phone,
		Status:        "active",
	}

	generatedID, err := s.Repo.Save(&newVehicle)
	if err != nil {
		fmt.Printf("Vehicle Save Error: %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save vehicle to database"})
		return
	}

	elapsed := time.Since(startTime).Nanoseconds()
	response := dto.CreateVehicleResponse{
		ID:            generatedID,
		VehicleNumber: newVehicle.VehicleNumber,
		Status:        newVehicle.Status,
		TimeNS:        fmt.Sprintf("%d", elapsed),
	}

	c.JSON(http.StatusCreated, response)
}

func (s *VehicleService) GetVehiclesHandler(c *gin.Context) {
	startTime := time.Now()

	vehicles, err := s.Repo.Get()
	if err != nil {
		fmt.Printf("Vehicle Fetch Error: %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}

	elapsed := time.Since(startTime).Nanoseconds()
	response := dto.GetVehicleResponse{
		Vehicles: vehicles,
		TimeNS:   fmt.Sprintf("%d", elapsed),
	}

	c.JSON(http.StatusOK, response)
}
