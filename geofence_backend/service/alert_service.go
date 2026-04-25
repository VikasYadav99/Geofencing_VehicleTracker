package service

import (
	"fmt"
	"geofence_backend/dto"
	"geofence_backend/model"
	"geofence_backend/repository"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type AlertService struct {
	Repo *repository.AlertRepository
}

func (s *AlertService) ConfigureAlertHandler(c *gin.Context) {
	startTime := time.Now()

	var req dto.ConfigureAlertRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		fmt.Printf("Alert request bind error: %v\n", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	req.EventType = repository.NormalizeAlertEventType(req.EventType)
	if !repository.IsValidAlertEventType(req.EventType) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid event_type, expected entry, exit, or both"})
		return
	}

	eventTypesToSave := []string{req.EventType}
	if req.EventType == "both" {
		eventTypesToSave = []string{"entry", "exit"}
	}

	alertIDs := make([]string, 0, len(eventTypesToSave))
	for _, et := range eventTypesToSave {
		alert := model.Alert{
			GeofenceID: req.GeofenceID,
			VehicleID:  req.VehicleID,
			EventType:  et,
		}

		alertID, err := s.Repo.Save(&alert)
		if err != nil {
			fmt.Printf("Alert save error: %v\n", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save alert configuration"})
			return
		}
		alertIDs = append(alertIDs, alertID)
	}

	elapsed := time.Since(startTime).Nanoseconds()
	response := dto.ConfigureAlertResponse{
		AlertID:    strings.Join(alertIDs, ","),
		GeofenceID: req.GeofenceID,
		VehicleID:  req.VehicleID,
		EventType:  req.EventType,
		Status:     "active",
		TimeNS:     fmt.Sprintf("%d", elapsed),
	}

	c.JSON(http.StatusCreated, response)
}

func (s *AlertService) GetAlertsHandler(c *gin.Context) {
	startTime := time.Now()

	var req dto.GetAlertsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		fmt.Printf("Alert query bind error: %v\n", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	alerts, err := s.Repo.Get(req.GeofenceID, req.VehicleID)
	if err != nil {
		fmt.Printf("Alert fetch error: %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch alerts"})
		return
	}

	elapsed := time.Since(startTime).Nanoseconds()
	response := dto.GetAlertsResponse{
		Alerts: alerts,
		TimeNS: fmt.Sprintf("%d", elapsed),
	}

	c.JSON(http.StatusOK, response)
}
