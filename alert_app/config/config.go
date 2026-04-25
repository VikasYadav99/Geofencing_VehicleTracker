package config

import (
	"fmt"
	"os"
	"strings"
)

type Config struct {
	HTTPPort      string
	DBUser        string
	DBPassword    string
	DBName        string
	DBHost        string
	DBPort        string
	KafkaBrokers  []string
	KafkaTopic    string
	KafkaGroupID  string
	AllowedEvents map[string]bool
}

func Load() Config {
	brokers := splitCSV(readEnv("KAFKA_BROKERS", "localhost:9092"))
	return Config{
		HTTPPort:      readEnv("HTTP_PORT", "8081"),
		DBUser:        readEnv("DB_USER", "postgres"),
		DBPassword:    readEnv("DB_PASSWORD", "password"),
		DBName:        readEnv("DB_NAME", "geofence_db"),
		DBHost:        readEnv("DB_HOST", "localhost"),
		DBPort:        readEnv("DB_PORT", "5432"),
		KafkaBrokers:  brokers,
		KafkaTopic:    readEnv("KAFKA_TOPIC", "geofence-events"),
		KafkaGroupID:  readEnv("KAFKA_GROUP_ID", "alert-app-consumer"),
		AllowedEvents: map[string]bool{"entry": true, "exit": true},
	}
}

func (c Config) PostgresConnString() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		c.DBHost,
		c.DBPort,
		c.DBUser,
		c.DBPassword,
		c.DBName,
	)
}

func readEnv(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func splitCSV(raw string) []string {
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}
