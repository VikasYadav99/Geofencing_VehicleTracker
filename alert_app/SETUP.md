# SETUP

## 1. Prerequisites and Dependencies

- Go 1.22+ (module currently targets Go 1.22.1)
- PostgreSQL 14+
- Apache Kafka (and Zookeeper, or a Kafka image in KRaft mode)
- Git

Optional tools for testing:

- `kcat` (publish test events to Kafka)
- `websocat` (test WebSocket stream from terminal)
- `curl` (API checks)

Go dependencies are managed by `go.mod` and installed via:

```bash
go mod tidy
```

---

## 2. Local Setup Instructions

### 2.1 Clone and install dependencies

```bash
git clone <your-repo-url>
cd alert_app
go mod tidy
```

### 2.2 Configure environment

Create a `.env` file in project root:

```env
HTTP_PORT=8081

KAFKA_BROKERS=localhost:9092
KAFKA_TOPIC=geofence-events
KAFKA_GROUP_ID=alert-app-consumer

DB_USER=postgres
DB_PASSWORD=password
DB_NAME=geofence_db
DB_HOST=localhost
DB_PORT=5432
```

### 2.3 Ensure database is ready

Use your existing `geofence_db` from geofence backend setup.

The app will:

- Reuse existing `alerts` table
- Auto-create `alert_event_history` table if missing

### 2.4 Start the app

```bash
go run .
```

Expected behavior on startup:

- Connects to PostgreSQL
- Connects to Kafka consumer group
- Starts HTTP server on `http://localhost:8081`

---

## 3. How to Run with Docker Compose

This repository does not currently include a compose file. You can create one as below.

### 3.1 Create `docker-compose.yml`

```yaml
version: "3.9"

services:
  zookeeper:
    image: confluentinc/cp-zookeeper:7.4.4
    environment:
      ZOOKEEPER_CLIENT_PORT: 2181
    ports:
      - "2181:2181"

  kafka:
    image: confluentinc/cp-kafka:7.4.4
    depends_on:
      - zookeeper
    ports:
      - "9092:9092"
    environment:
      KAFKA_BROKER_ID: 1
      KAFKA_ZOOKEEPER_CONNECT: zookeeper:2181
      KAFKA_ADVERTISED_LISTENERS: PLAINTEXT://localhost:9092
      KAFKA_LISTENERS: PLAINTEXT://0.0.0.0:9092
      KAFKA_OFFSETS_TOPIC_REPLICATION_FACTOR: 1

  postgres:
    image: postgres:16
    environment:
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: password
      POSTGRES_DB: geofence_db
    ports:
      - "5432:5432"
    volumes:
      - pgdata:/var/lib/postgresql/data

volumes:
  pgdata:
```

### 3.2 Start dependencies

```bash
docker compose up -d
```

### 3.3 Run app on host machine

```bash
go run .
```

Note: You can also containerize the app itself, but the current repo does not include a `Dockerfile`.

---

## 4. API Testing Guide (with curl examples)

### 4.1 Health check

```bash
curl -s http://localhost:8081/health
```

Expected:

```json
{"status":"ok"}
```

### 4.2 Fetch recent stored alerts

```bash
curl -s "http://localhost:8081/alerts/recent?limit=10"
```

Expected: JSON array of alert payloads.

### 4.3 Publish a sample event to Kafka

Using `kcat`:

```bash
echo '{"event_id":"evt_999","event_type":"entry","timestamp":"2025-01-15T10:35:00Z","vehicle":{"vehicle_id":"veh_456","vehicle_number":"KA-01-AB-1234","driver_name":"John Doe"},"geofence":{"geofence_id":"geo_123","geofence_name":"Downtown Delivery Zone","category":"delivery_zone"},"location":{"latitude":37.7849,"longitude":-122.4194}}' \
| kcat -b localhost:9092 -t geofence-events -P
```

Then check recent alerts again:

```bash
curl -s "http://localhost:8081/alerts/recent?limit=10"
```

### 4.4 Test WebSocket feed from terminal (optional)

```bash
websocat ws://localhost:8081/ws/alerts
```

You will receive each alert in real time as JSON.

---

## 5. Frontend Usage Guide

The application already serves a browser dashboard.

### 5.1 Open dashboard

- URL: `http://localhost:8081/`

### 5.2 What you will see

- Connection status (connected/disconnected)
- Live cards for `entry` / `exit` events
- Vehicle, driver, geofence, and location details

### 5.3 How real-time updates appear

- Dashboard opens WebSocket connection to `/ws/alerts`
- Every Kafka event processed by app is pushed instantly to dashboard

If dashboard shows "Disconnected", verify app is running and browser can access port `8081`.

---

## 6. Architecture Overview (Optional)

High-level flow:

1. Producer app detects geofence entry/exit and publishes event to Kafka topic `geofence-events`
2. `alert_app` Kafka consumer reads event
3. Alert service validates event type (`entry` / `exit`)
4. Repository writes:
   - lightweight row in `alerts`
   - full JSON payload in `alert_event_history`
5. WebSocket hub broadcasts same payload to all connected clients
6. Frontend dashboard displays event in real time

Core modules:

- `config/`: environment loading and connection config
- `dto/`: event payload contract
- `repository/`: PostgreSQL schema + persistence
- `service/`: Kafka consume loop + alert processing + WebSocket hub
- `web/`: browser dashboard
