package main

import (
	"context"
	"database/sql"
	"fmt"
	"geofence_backend/kafka"
	"geofence_backend/repository"
	"geofence_backend/service"
	"net/http"

	"github.com/gin-gonic/gin"

	"log"
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()

	if err != nil {
		log.Printf(".env not loaded, using existing environment variables: %v", err)
	}

	dbUser := os.Getenv("DB_USER")
	dbPass := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")
	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")

	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable", dbHost, dbPort, dbUser, dbPass, dbName)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		panic(err)
	}
	defer db.Close()

	pingCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(pingCtx); err != nil {
		log.Fatalf("Database connection failed (host=%s port=%s db=%s user=%s): %v", dbHost, dbPort, dbName, dbUser, err)
	}
	log.Printf("Database connection successful (host=%s port=%s db=%s)", dbHost, dbPort, dbName)

	var eventProducer *kafka.EventProducer
	kafkaBrokers := strings.TrimSpace(os.Getenv("KAFKA_BROKERS"))
	kafkaTopic := strings.TrimSpace(os.Getenv("KAFKA_TOPIC"))
	if kafkaTopic == "" {
		kafkaTopic = "geofence-events"
	}
	if kafkaBrokers != "" {
		brokers := strings.Split(kafkaBrokers, ",")
		eventProducer = kafka.NewEventProducer(brokers, kafkaTopic)
		defer eventProducer.Close()
		fmt.Printf("Kafka producer enabled. topic=%s brokers=%v\n", kafkaTopic, brokers)
	} else {
		fmt.Printf("Kafka producer disabled. Set KAFKA_BROKERS to enable event publishing.\n")
	}

	// Initialize Repository
	geoFenceRepo := repository.NewGeofenceRepository(db)
	vehicleRepo := repository.NewVehicleRepository(db)
	vehicleLocationRepo := repository.NewVehicleLocationRepository(db, eventProducer)
	alertRepo := repository.NewAlertRepository(db)
	violationRepo := repository.NewViolationRepository(db)

	// Initialize Service (which contains handlers)
	geoService := &service.GeofenceService{Repo: geoFenceRepo}
	vehicleService := &service.VehicleService{Repo: vehicleRepo}
	vehicleLocationService := &service.VehicleLocationService{Repo: vehicleLocationRepo}
	alertService := &service.AlertService{Repo: alertRepo}
	violationService := &service.ViolationService{Repo: violationRepo}

	r := gin.Default()
	r.Use(corsMiddleware())

	// Routes
	r.POST("/geofences", geoService.CreateGeofenceHandler)
	r.GET("/geofences", geoService.GetGeofencesHandler)
	r.POST("/vehicles", vehicleService.CreateVehicleHandler)
	r.GET("/vehicles", vehicleService.GetVehiclesHandler)
	r.POST("/vehicle/location", vehicleLocationService.CreateVehicleLocationHandler)
	r.GET("/vehicles/location/:vehicle_id", vehicleLocationService.GetVehicleLocationHandler)
	r.POST("/alerts/configure", alertService.ConfigureAlertHandler)
	r.GET("/alerts", alertService.GetAlertsHandler)
	r.GET("/violations/history", violationService.GetViolationsHistoryHandler)

	r.Run(":8080")
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}
