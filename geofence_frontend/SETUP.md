# SETUP.md

## 1. Prerequisites and Dependencies

### System Requirements
- Linux, macOS, or Windows (WSL is recommended on Windows)
- Git
- Node.js 18+ and npm 9+
- Go 1.22+
- PostgreSQL 14+
- Apache Kafka and Zookeeper (or Redpanda/Kafka-compatible broker)
- Docker and Docker Compose (for containerized run)

### Repositories
- Frontend: this repository
- Backend API: https://github.com/VikasYadav99/Geofencing_Backend
- Realtime alert service: https://github.com/VikasYadav99/Geofencing_Alert_App

### Frontend Dependencies
Installed via npm:
- react
- react-dom
- vite
- axios
- react-leaflet
- leaflet
- react-hot-toast
- dayjs

## 2. Local Setup Instructions

### Step A: Clone all repos

```bash
git clone https://github.com/VikasYadav99/Geofencing_Backend.git
git clone https://github.com/VikasYadav99/Geofencing_Alert_App.git
git clone https://github.com/VikasYadav99/geofence_frontend.git
```

### Step B: Setup PostgreSQL
1. Create database `geofence_db`.
2. Run backend schema if required by your backend repository docs.
3. Ensure DB credentials are available to backend and alert service.

### Step C: Start Kafka
Start Kafka and confirm broker is reachable on `localhost:9092`.

### Step D: Configure and run backend API
Inside `Geofencing_Backend` create `.env`:

```env
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=geofence_db
DB_HOST=localhost
DB_PORT=5432
KAFKA_BROKERS=localhost:9092
KAFKA_TOPIC=geofence-events
```

Run:

```bash
go mod tidy
go run .
```

Backend default URL: `http://localhost:8080`

### Step E: Configure and run alert app
Inside `Geofencing_Alert_App` create `.env`:

```env
HTTP_PORT=8081
KAFKA_BROKERS=localhost:9092
KAFKA_TOPIC=geofence-events
KAFKA_GROUP_ID=alert-app-consumer
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=geofence_db
DB_HOST=localhost
DB_PORT=5432
```

Run:

```bash
go mod tidy
go run .
```

Alert app default URL: `http://localhost:8081`
WebSocket endpoint: `ws://localhost:8081/ws/alerts`

### Step F: Configure and run frontend
Inside this repository:

```bash
cp .env.example .env
npm install
npm run dev
```

Frontend dev URL: `http://localhost:5173`

## 3. How to Run with Docker Compose

If your backend repository already includes Docker Compose:

```bash
cd Geofencing_Backend
docker compose up --build
```

If your backend repository does not include Docker Compose yet, create a compose file in your infrastructure repo with services for:
- postgres
- kafka (and zookeeper if needed)
- backend API
- alert app
- frontend

Then run:

```bash
docker compose up --build
```

Recommended port mapping:
- Frontend: `5173`
- Backend API: `8080`
- Alert app: `8081`
- Postgres: `5432`
- Kafka: `9092`

Important: if frontend runs in your browser on the host machine, the alert service container must publish port `8081` (for both `GET /alerts/recent` and `WS /ws/alerts`).

## 4. API Testing Guide with Example curl Commands

Base URL:

```bash
export BASE_URL=http://localhost:8080
```

### 4.1 Create geofence

```bash
curl -X POST "$BASE_URL/geofences" \
  -H "Content-Type: application/json" \
  -d '{
    "name":"Downtown Delivery Zone",
    "description":"Main delivery area",
    "coordinates":[
      [28.6139,77.2090],
      [28.6239,77.2090],
      [28.6239,77.2190],
      [28.6139,77.2190],
      [28.6139,77.2090]
    ],
    "category":"delivery_zone"
  }'
```

### 4.2 List geofences

```bash
curl "$BASE_URL/geofences"
```

### 4.3 Register vehicle

```bash
curl -X POST "$BASE_URL/vehicles" \
  -H "Content-Type: application/json" \
  -d '{
    "vehicle_number":"KA-01-AB-1234",
    "driver_name":"John Doe",
    "vehicle_type":"truck",
    "phone":"+1234567890"
  }'
```

### 4.4 List vehicles

```bash
curl "$BASE_URL/vehicles"
```

### 4.5 Update vehicle location
Note: route is `POST /vehicle/location`.

```bash
curl -X POST "$BASE_URL/vehicle/location" \
  -H "Content-Type: application/json" \
  -d '{
    "vehicle_id":"veh_456",
    "latitude":28.6195,
    "longitude":77.2140,
    "timestamp":"2026-04-12T12:00:00Z"
  }'
```

### 4.6 Get vehicle current location

```bash
curl "$BASE_URL/vehicles/location/veh_456"
```

### 4.7 Configure alert

```bash
curl -X POST "$BASE_URL/alerts/configure" \
  -H "Content-Type: application/json" \
  -d '{
    "geofence_id":"geo_123",
    "vehicle_id":"veh_456",
    "event_type":"entry"
  }'
```

### 4.8 List alert configurations

```bash
curl "$BASE_URL/alerts"
```

### 4.9 Violation history

```bash
curl "$BASE_URL/violations/history?limit=50"
```

### 4.10 Alert app health and recent alerts

```bash
curl "http://localhost:8081/health"
curl "http://localhost:8081/alerts/recent?limit=20"
```

## 5. Frontend Usage Guide

1. Open the app in browser (`http://localhost:5173`).
2. In Map Workspace:
   - Select Draw Geofence mode and click map points to form polygon.
   - Save geofence from Create Geofence panel.
3. Register vehicles from Vehicle Management panel.
4. Use Location Updates:
   - Select a vehicle.
   - Either enter coordinates manually or pick point from map.
   - Submit update to persist location.
5. Configure alert rules from Alert Configuration panel.
6. Watch Live Alerts Feed for realtime entry/exit events.
7. Use Violation History filters for reporting.

## 6. Architecture Overview (Optional)

### High-level flow
1. Frontend calls backend REST APIs (`:8080`) for geofences, vehicles, location updates, alert rules, and violations.
2. Backend evaluates geofence transitions during location updates and publishes events to Kafka topic (`geofence-events`).
3. Alert app consumes Kafka events, stores alerts, and broadcasts them to clients via WebSocket (`/ws/alerts`).
4. Frontend listens to WebSocket and updates Live Alerts Feed in real time.

### Components
- React frontend (Vite)
- Go backend API service
- Go alert streaming service
- PostgreSQL for persistence
- Kafka for eventing
