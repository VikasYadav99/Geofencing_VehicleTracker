# SETUP Guide

## 1) Prerequisites and Dependencies

Required tools:

- Go 1.25+
- PostgreSQL 14+
- Apache Kafka (KRaft or ZooKeeper mode)
- Git
- curl
- jq (optional, for pretty JSON output)

Go dependencies are managed through:

- go.mod
- go.sum

Install/update dependencies:

```bash
go mod tidy
```

## 2) Local Setup Instructions

### 2.1 Clone and enter project

```bash
git clone <your-repo-url>
cd geofence_backend
```

### 2.2 Configure environment variables

Create .env in project root:

```env
DB_USER=postgres
DB_PASSWORD=your_secure_password
DB_NAME=geofence_db
DB_HOST=localhost
DB_PORT=5432

KAFKA_BROKERS=localhost:9092
KAFKA_TOPIC=geofence-events
```

Notes:

- If KAFKA_BROKERS is empty, Kafka publishing is disabled.
- If KAFKA_TOPIC is empty, app uses geofence-events by default.

### 2.3 Create database and apply schema

```bash
createdb geofence_db
psql -U postgres -d geofence_db -f schema.sql
```

### 2.4 Start Kafka

KRaft mode:

```bash
cd /path/to/kafka
bin/kafka-server-start.sh config/kraft/server.properties
```

ZooKeeper mode:

```bash
cd /path/to/kafka
bin/zookeeper-server-start.sh config/zookeeper.properties
# new terminal
bin/kafka-server-start.sh config/server.properties
```

Create topic:

```bash
bin/kafka-topics.sh --create \
  --topic geofence-events \
  --bootstrap-server localhost:9092 \
  --partitions 1 \
  --replication-factor 1
```

### 2.5 Run application

```bash
go run main.go
```

Server default:

- http://localhost:8080

## 3) How to Run with Docker Compose

This repository currently does not contain a docker-compose.yml.
Use the below template to run PostgreSQL + Kafka + app together.

Create docker-compose.yml in project root:

```yaml
version: "3.9"

services:
  postgres:
    image: postgres:16
    container_name: geofence-postgres
    environment:
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: postgres
      POSTGRES_DB: geofence_db
    ports:
      - "5432:5432"
    volumes:
      - pgdata:/var/lib/postgresql/data

  kafka:
    image: bitnami/kafka:3.7
    container_name: geofence-kafka
    ports:
      - "9092:9092"
    environment:
      - KAFKA_CFG_NODE_ID=1
      - KAFKA_CFG_PROCESS_ROLES=broker,controller
      - KAFKA_CFG_CONTROLLER_LISTENER_NAMES=CONTROLLER
      - KAFKA_CFG_LISTENERS=PLAINTEXT://:9092,CONTROLLER://:9093
      - KAFKA_CFG_ADVERTISED_LISTENERS=PLAINTEXT://localhost:9092
      - KAFKA_CFG_LISTENER_SECURITY_PROTOCOL_MAP=CONTROLLER:PLAINTEXT,PLAINTEXT:PLAINTEXT
      - KAFKA_CFG_CONTROLLER_QUORUM_VOTERS=1@kafka:9093
      - KAFKA_CFG_OFFSETS_TOPIC_REPLICATION_FACTOR=1
      - ALLOW_PLAINTEXT_LISTENER=yes

  app:
    image: golang:1.25
    container_name: geofence-app
    working_dir: /app
    volumes:
      - ./:/app
    command: sh -c "go mod tidy && go run main.go"
    environment:
      DB_USER: postgres
      DB_PASSWORD: postgres
      DB_NAME: geofence_db
      DB_HOST: postgres
      DB_PORT: 5432
      KAFKA_BROKERS: kafka:9092
      KAFKA_TOPIC: geofence-events
    ports:
      - "8080:8080"
    depends_on:
      - postgres
      - kafka

volumes:
  pgdata:
```

Run stack:

```bash
docker compose up -d
```

Apply schema inside DB container (first time):

```bash
docker cp schema.sql geofence-postgres:/schema.sql
docker exec -it geofence-postgres psql -U postgres -d geofence_db -f /schema.sql
```

## 4) API Testing Guide (curl Examples)

### 4.1 Create geofence

```bash
curl -X POST http://localhost:8080/geofences \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Downtown Delivery Zone",
    "description": "San Francisco downtown delivery area",
    "coordinates": [
      [37.7749, -122.4194],
      [37.7849, -122.4094],
      [37.7849, -122.4294],
      [37.7649, -122.4294],
      [37.7649, -122.4094]
    ],
    "category": "delivery_zone"
  }' | jq '.'
```

### 4.2 Create vehicle

```bash
curl -X POST http://localhost:8080/vehicles \
  -H "Content-Type: application/json" \
  -d '{
    "vehicle_number": "KA-01-AB-1234",
    "driver_name": "John Doe",
    "vehicle_type": "truck",
    "phone": "+1234567890"
  }' | jq '.'
```

### 4.3 Configure alert

```bash
curl -X POST http://localhost:8080/alerts/configure \
  -H "Content-Type: application/json" \
  -d '{
    "geofence_id": "1",
    "vehicle_id": "1",
    "event_type": "both"
  }' | jq '.'
```

### 4.4 Send vehicle location

```bash
curl -X POST http://localhost:8080/vehicle/location \
  -H "Content-Type: application/json" \
  -d '{
    "vehicle_id": "1",
    "latitude": 37.7749,
    "longitude": -122.4194,
    "timestamp": "2025-01-15T10:35:00Z"
  }' | jq '.'
```

### 4.5 Read violations history

```bash
curl -G http://localhost:8080/violations/history \
  --data-urlencode "vehicle_id=1" \
  --data-urlencode "limit=100" | jq '.'
```

### 4.6 Consume Kafka messages

```bash
cd /path/to/kafka
bin/kafka-console-consumer.sh \
  --topic geofence-events \
  --bootstrap-server localhost:9092 \
  --from-beginning
```

## 5) Frontend Usage Guide

There is no frontend app in this repository currently. Any frontend (React, Vue, Angular, mobile) can consume the APIs.

Suggested client flow:

1. Configure alert using POST /alerts/configure.
2. Send periodic GPS updates using POST /vehicle/location.
3. Display current position from GET /vehicles/location/{vehicle_id}.
4. Show historical events from GET /violations/history.

Frontend integration tips:

- Use ISO 8601 UTC timestamps (example: 2025-01-15T10:35:00Z).
- Poll violations history for timeline views.
- Show entry/exit badges based on event_type.

## 6) Architecture Overview (Optional)

High-level components:

- main.go: startup, env loading, route wiring
- service/: request validation and API orchestration
- repository/: database access and geofence/event business persistence
- kafka/: event producer for entry/exit notifications
- dto/: API request/response contracts
- model/: core domain entities

Runtime flow:

1. Vehicle location arrives at POST /vehicle/location.
2. Repository computes geofence membership transitions.
3. Entry/exit events are stored in DB.
4. If alert config matches (or region is restricted), event is published to Kafka.
