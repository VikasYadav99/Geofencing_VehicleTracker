# Geofence Platform

This repository contains a containerized geofencing system with three main application services:
- `frontend` (React + Vite UI)
- `backend` (Go API for geofences, vehicles, alerts, violations)
- `alert_app` (Go service that consumes Kafka events and pushes realtime alerts)

It also includes infrastructure services:
- PostgreSQL (`db-server`)
- Kafka-compatible broker via Redpanda (`kafka`)

## Services Overview

### Frontend
Location: `geofence_frontend/`

Purpose:
- Dashboard to manage geofences and vehicles
- Trigger location updates
- View alerts and violations
- Receive realtime alert updates over WebSocket

Runs in container:
- Service name: `geofence-frontend`
- Host URL: `http://localhost:5143`

### Backend
Location: `geofence_backend/`

Purpose:
- REST API for geofences, vehicles, location updates, alert configuration, and violation history
- Persists data into PostgreSQL
- Publishes geofence entry/exit events to Kafka topic `geofence-events`

Runs in container:
- Service name: `geofence-backend`
- Host URL: `http://localhost:8080`

Sample endpoints:
- `POST /geofences`
- `GET /geofences`
- `POST /vehicles`
- `GET /vehicles`
- `POST /vehicle/location`
- `GET /vehicles/location/:vehicle_id`
- `POST /alerts/configure`
- `GET /alerts`
- `GET /violations/history`

### alert_app
Location: `alert_app/`

Purpose:
- Consumes backend geofence events from Kafka
- Stores alert records in PostgreSQL
- Broadcasts realtime alerts to connected WebSocket clients

Runs in container:
- Service name: `geofence-alert`
- Host URL: `http://localhost:8081`

Endpoints:
- `GET /` (alert dashboard)
- `GET /alerts/recent?limit=50`
- `GET /ws/alerts` (WebSocket)
- `GET /health`

## Application Setup Using app.yaml

Compose file: `app.yaml`

### 1. Start all services

```bash
docker compose -f app.yaml up -d
```

### 2. Check container status

```bash
docker compose -f app.yaml ps
```

### 3. View logs (all services)

```bash
docker compose -f app.yaml logs -f
```

### 4. Stop and remove containers

```bash
docker compose -f app.yaml down
```

## Links to Interact with the App

- Frontend UI: `http://localhost:5143`
- Backend API base: `http://localhost:8080`
- Alert service dashboard: `http://localhost:8081`
- Alert WebSocket endpoint: `ws://localhost:8081/ws/alerts`

## Useful Quick Checks

Check frontend is reachable:

```bash
curl -I http://localhost:5143
```

Check backend geofences endpoint:

```bash
curl http://localhost:8080/geofences
```

Check alert service health:

```bash
curl http://localhost:8081/health
```

## Notes

- Service-to-service communication works through Docker Compose networking using service names from `app.yaml`.
- If you change ports in `app.yaml`, update the URLs above accordingly.
