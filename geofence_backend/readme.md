# Geofence Backend Setup Guide

This guide explains how to:

- Set PostgreSQL credentials
- Start Kafka
- Configure Kafka environment values
- Run the app

## Prerequisites

- Go 1.25+
- PostgreSQL running locally or remotely
- Apache Kafka installed
- Optional: jq for pretty JSON output in curl tests

## 1) Configure Environment Variables

Create a `.env` file in the project root with at least these values:

```env
DB_USER=postgres
DB_PASSWORD=your_secure_password
DB_NAME=geofence_db
DB_HOST=localhost
DB_PORT=5432

# Kafka (required only if you want event publishing)
KAFKA_BROKERS=localhost:9092
KAFKA_TOPIC=geofence-events
```

Notes:

- If `KAFKA_BROKERS` is empty, Kafka publishing is disabled.
- If `KAFKA_TOPIC` is empty, the app uses `geofence-events`.

## 2) PostgreSQL Setup

Create database (if not created yet):

```bash
createdb geofence_db
```

Apply schema manually:

```bash
psql -U postgres -d geofence_db -f schema.sql
```

Or rely on repository bootstrap logic to create missing tables on app startup.

## 3) Start Kafka

Choose one mode based on your Kafka installation.

### Option A: KRaft mode (newer Kafka)

```bash
cd /path/to/kafka
bin/kafka-server-start.sh config/kraft/server.properties
```

### Option B: ZooKeeper mode (older Kafka)

Start ZooKeeper in terminal 1:

```bash
cd /path/to/kafka
bin/zookeeper-server-start.sh config/zookeeper.properties
```

Start Kafka in terminal 2:

```bash
cd /path/to/kafka
bin/kafka-server-start.sh config/server.properties
```

## 4) Create Kafka Topic

```bash
cd /path/to/kafka
bin/kafka-topics.sh --create \
	--topic geofence-events \
	--bootstrap-server localhost:9092 \
	--partitions 1 \
	--replication-factor 1
```

Check topic list:

```bash
bin/kafka-topics.sh --list --bootstrap-server localhost:9092
```

## 5) Kafka Credentials / Security

Current application code uses Kafka in plaintext mode through broker list and topic only.

- Supported in code now:
	- `KAFKA_BROKERS`
	- `KAFKA_TOPIC`
- Not yet supported in code:
	- SASL username/password
	- TLS certificates

If your Kafka cluster requires authentication, add SASL/TLS support in producer config before connecting to that cluster.

## 6) Install Dependencies and Run App

From project root:

```bash
go mod tidy
go run main.go
```

Server starts on:

```text
http://localhost:8080
```

## 7) Verify Kafka Messages Are Being Published

Run a Kafka consumer:

```bash
cd /path/to/kafka
bin/kafka-console-consumer.sh \
	--topic geofence-events \
	--bootstrap-server localhost:9092 \
	--from-beginning
```

Then trigger location updates that produce entry/exit events. Messages will appear in consumer output when:

- Matching active alert is configured for `(vehicle_id, geofence_id, event_type)`, or
- Geofence category is `restricted_zone`

## 8) Quick Health Check

```bash
curl -X GET "http://localhost:8080/geofences"
curl -X GET "http://localhost:8080/vehicles"
curl -G "http://localhost:8080/violations/history" --data-urlencode "limit=10"
```

## 9) End-to-End Curl Test Commands

Run these in order.

### 9.1 Create Geofence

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

### 9.2 Create Vehicle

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

### 9.3 Configure Alert (entry/exit/both)

```bash
curl -X POST http://localhost:8080/alerts/configure \
	-H "Content-Type: application/json" \
	-d '{
		"geofence_id": "1",
		"vehicle_id": "1",
		"event_type": "both"
	}' | jq '.'
```

### 9.4 Update Vehicle Location (inside geofence)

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

### 9.5 Update Vehicle Location (outside geofence)

```bash
curl -X POST http://localhost:8080/vehicle/location \
	-H "Content-Type: application/json" \
	-d '{
		"vehicle_id": "1",
		"latitude": 37.7000,
		"longitude": -122.5000,
		"timestamp": "2025-01-15T10:45:00Z"
	}' | jq '.'
```

### 9.6 Read Configured Alerts

```bash
curl -G http://localhost:8080/alerts \
	--data-urlencode "geofence_id=1" \
	--data-urlencode "vehicle_id=1" | jq '.'
```

### 9.7 Read Violations History

```bash
curl -G http://localhost:8080/violations/history \
	--data-urlencode "vehicle_id=1" \
	--data-urlencode "geofence_id=1" \
	--data-urlencode "start_date=2025-01-01T00:00:00Z" \
	--data-urlencode "end_date=2025-12-31T23:59:59Z" \
	--data-urlencode "limit=100" | jq '.'
```

### 9.8 Read Kafka Topic Messages

```bash
cd /path/to/kafka
bin/kafka-console-consumer.sh \
	--topic geofence-events \
	--bootstrap-server localhost:9092 \
	--from-beginning
```
