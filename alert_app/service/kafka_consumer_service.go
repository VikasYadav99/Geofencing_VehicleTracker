package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"alert_app/dto"

	"github.com/segmentio/kafka-go"
)

type KafkaConsumerService struct {
	reader       *kafka.Reader
	alertService *AlertService
}

func NewKafkaConsumerService(brokers []string, topic, groupID string, alertService *AlertService) *KafkaConsumerService {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:     brokers,
		Topic:       topic,
		GroupID:     groupID,
		MinBytes:    1,
		MaxBytes:    10e6,
		MaxWait:     500 * time.Millisecond,
		StartOffset: kafka.LastOffset,
	})

	return &KafkaConsumerService{reader: reader, alertService: alertService}
}

func (s *KafkaConsumerService) Start(ctx context.Context) error {
	for {
		msg, err := s.reader.ReadMessage(ctx)
		if err != nil {
			if errors.Is(err, context.Canceled) {
				return nil
			}
			return fmt.Errorf("read kafka message: %w", err)
		}

		var event dto.AlertEventMessage
		if err := json.Unmarshal(msg.Value, &event); err != nil {
			log.Printf("invalid kafka payload on topic=%s partition=%d offset=%d: %v", msg.Topic, msg.Partition, msg.Offset, err)
			continue
		}

		event.EventType = strings.ToLower(strings.TrimSpace(event.EventType))
		if err := s.alertService.ProcessEvent(ctx, event); err != nil {
			log.Printf("alert processing failed for event_id=%s: %v", event.EventID, err)
			continue
		}
	}
}

func (s *KafkaConsumerService) Close() error {
	return s.reader.Close()
}
