package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"

	"alert_app/dto"
	"alert_app/repository"
)

type AlertService struct {
	repo          *repository.AlertRepository
	hub           *WebSocketHub
	allowedEvents map[string]bool
}

func NewAlertService(repo *repository.AlertRepository, hub *WebSocketHub, allowedEvents map[string]bool) *AlertService {
	return &AlertService{repo: repo, hub: hub, allowedEvents: allowedEvents}
}

func (s *AlertService) ProcessEvent(ctx context.Context, event dto.AlertEventMessage) error {
	event.EventType = strings.ToLower(strings.TrimSpace(event.EventType))
	if !s.allowedEvents[event.EventType] {
		return fmt.Errorf("event_type %q is not configured for alerting", event.EventType)
	}
	if event.EventID == "" {
		return fmt.Errorf("event_id is required")
	}
	if event.Timestamp.IsZero() {
		return fmt.Errorf("timestamp is required")
	}

	if err := s.repo.Save(ctx, event); err != nil {
		return err
	}

	payload, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("marshal alert for websocket: %w", err)
	}

	// Broadcast is non-blocking so Kafka consumption is not stalled by slow clients.
	s.hub.Broadcast(payload)
	return nil
}

func (s *AlertService) GetRecentAlertsHandler(w http.ResponseWriter, r *http.Request) {
	limit := 50
	if rawLimit := strings.TrimSpace(r.URL.Query().Get("limit")); rawLimit != "" {
		parsed, err := strconv.Atoi(rawLimit)
		if err != nil || parsed <= 0 || parsed > 500 {
			http.Error(w, "invalid limit; expected 1..500", http.StatusBadRequest)
			return
		}
		limit = parsed
	}

	payloads, err := s.repo.GetRecentPayloads(r.Context(), limit)
	if err != nil {
		log.Printf("failed to fetch recent alerts: %v", err)
		http.Error(w, "failed to fetch alerts", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(payloads); err != nil {
		log.Printf("failed to encode recent alerts response: %v", err)
	}
}
