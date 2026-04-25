package service

import (
	"fmt"
	"geofence_backend/dto"
	"geofence_backend/repository"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type ViolationService struct {
	Repo *repository.ViolationRepository
}

func (s *ViolationService) GetViolationsHistoryHandler(c *gin.Context) {
	startTime := time.Now()

	var req dto.GetViolationsHistoryRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		fmt.Printf("Violation query bind error: %v\n", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	limit := req.Limit
	if limit <= 0 {
		limit = 50
	}
	if limit > 500 {
		limit = 500
	}

	var startDate *time.Time
	if req.StartDate != "" {
		parsed, err := time.Parse(time.RFC3339, req.StartDate)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid start_date, expected ISO 8601 (RFC3339)"})
			return
		}
		startDate = &parsed
	}

	var endDate *time.Time
	if req.EndDate != "" {
		parsed, err := time.Parse(time.RFC3339, req.EndDate)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid end_date, expected ISO 8601 (RFC3339)"})
			return
		}
		endDate = &parsed
	}

	if startDate != nil && endDate != nil && endDate.Before(*startDate) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "end_date must be greater than or equal to start_date"})
		return
	}

	violations, totalCount, err := s.Repo.GetHistory(req.VehicleID, req.GeofenceID, startDate, endDate, limit)
	if err != nil {
		fmt.Printf("Violation history fetch error: %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch violations history"})
		return
	}

	elapsed := time.Since(startTime).Nanoseconds()
	response := dto.GetViolationsHistoryResponse{
		Violations: violations,
		TotalCount: totalCount,
		TimeNS:     fmt.Sprintf("%d", elapsed),
	}

	c.JSON(http.StatusOK, response)
}
