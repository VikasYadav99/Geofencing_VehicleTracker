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

type GeofenceService struct {
	Repo *repository.GeofenceRepository
}

func (s *GeofenceService) CreateGeofenceHandler(c *gin.Context) {
	// Start timer immediately
	startTime := time.Now()
	
	var req dto.CreateGeofenceRequest

	// 1. Bind JSON to Request DTO
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if !req.Category.IsValid() {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid category",
			"received": req.Category,
			"valid_types": []string{"delivery_zone", "restricted_zone", "toll_zone", "customer_area"},
		})
		return
	}

	// 2. Map DTO to Model
	newGeo := model.Geofence{
		Name:        req.Name,
		Description: req.Description,
		Points:      req.Coordinates,
		ZoneType:    req.Category,
	}

	// 3. Save to Repository (ID is generated here)
	generatedID, err := s.Repo.Save(&newGeo)

	fmt.Printf("Database Error: %v\n", err)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save geofence to database"})
		return
	}

	// 4. Calculate elapsed time in Nanoseconds
	elapsed := time.Since(startTime).Nanoseconds()

	// 5. Build Response following CreateGeofenceResponse structure exactly
	response := dto.CreateGeofenceResponse{
		ID:     generatedID,
		Name:   newGeo.Name,
		Status: "active",
		TimeNS: elapsed, // Now correctly using int64
	}

	c.JSON(http.StatusCreated, response)
}

func (s *GeofenceService) GetGeofencesHandler(c *gin.Context) {
	startTime := time.Now()

	// 1. Capture query parameter
	categoryStr := c.Query("category")

	var categoryPtr *string
	if categoryStr != "" {
		categoryPtr = &categoryStr
	}

	// 2. Fetch from Repository
	data, err := s.Repo.Get(categoryPtr)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}

	// 3. Calculate time
	elapsed := time.Since(startTime).Nanoseconds()

	// 4. Build Response using DTO
	response := dto.GetGeofenceResponse{
		Geofences: data,
		TimeNS:    fmt.Sprintf("%d", elapsed),
	}

	c.JSON(http.StatusOK, response)
}
