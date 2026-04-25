package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"alert_app/config"
	"alert_app/repository"
	"alert_app/service"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {
	_ = godotenv.Load()

	cfg := config.Load()

	db, err := sql.Open("postgres", cfg.PostgresConnString())
	if err != nil {
		log.Fatalf("failed to open db connection: %v", err)
	}
	defer db.Close()

	ctx := context.Background()
	alertRepo := repository.NewAlertRepository(db)
	if err := alertRepo.Health(ctx); err != nil {
		log.Fatalf("database is unreachable: %v", err)
	}
	if err := alertRepo.EnsureSchema(ctx); err != nil {
		log.Fatalf("failed to ensure alert schema: %v", err)
	}

	hub := service.NewWebSocketHub()
	go hub.Run()

	alertService := service.NewAlertService(alertRepo, hub, cfg.AllowedEvents)

	kafkaConsumer := service.NewKafkaConsumerService(cfg.KafkaBrokers, cfg.KafkaTopic, cfg.KafkaGroupID, alertService)
	defer kafkaConsumer.Close()

	consumerCtx, cancelConsumer := context.WithCancel(context.Background())
	defer cancelConsumer()

	go func() {
		log.Printf("kafka consumer started: brokers=%v topic=%s group_id=%s", cfg.KafkaBrokers, cfg.KafkaTopic, cfg.KafkaGroupID)
		if err := kafkaConsumer.Start(consumerCtx); err != nil {
			log.Printf("kafka consumer stopped with error: %v", err)
		}
	}()

	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.Dir("web")))
	mux.HandleFunc("/ws/alerts", hub.ServeWS)
	mux.HandleFunc("/alerts/recent", alertService.GetRecentAlertsHandler)
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		response := map[string]string{"status": "ok"}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(response)
	})

	httpServer := &http.Server{
		Addr:              ":" + cfg.HTTPPort,
		Handler:           withCORS(mux),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("alert_app listening on :%s", cfg.HTTPPort)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("http server failed: %v", err)
		}
	}()

	shutdownSignals := make(chan os.Signal, 1)
	signal.Notify(shutdownSignals, os.Interrupt, syscall.SIGTERM)
	<-shutdownSignals

	log.Printf("shutdown signal received")
	cancelConsumer()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		log.Printf("graceful shutdown failed: %v", err)
	}
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
