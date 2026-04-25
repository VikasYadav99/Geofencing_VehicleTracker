# alert_app

Real-time geofence alert delivery service.

This service:
- Consumes geofence entry/exit events from Kafka (`geofence-events` by default)
- Stores every alert payload in PostgreSQL for historical records
- Broadcasts the same payload in real-time to all connected WebSocket clients

## Project Structure

- `dto/`: input/output payload contracts
- `models/`: persistence models
- `repository/`: database access
- `service/`: Kafka consumer, alert processing, WebSocket hub
- `config/`: environment-based configuration

## Environment

Make `.env` file and add Kafka and DB credentials

Required variables:

```env
KAFKA_BROKERS=localhost:9092
KAFKA_TOPIC=geofence-events

DB_USER=postgres
DB_PASSWORD=password
DB_NAME=geofence_db
DB_HOST=localhost
DB_PORT=5432
```

## Run

```bash
go run .
```

## Build

```bash
go build ./...
```

## Endpoints

- `GET /`: alert dashboard (open in browser at `http://localhost:8081/`)
- `GET /ws/alerts`: WebSocket endpoint for real-time alerts
- `GET /alerts/recent?limit=50`: fetch recent persisted alerts (default `50`, max `500`)
- `GET /health`: health check

## Alert Dashboard

![Alert Dashboard](images/image.png)

## WebSocket Message Format

The payload sent to clients is exactly the Kafka event payload:

```json
{
	"event_id": "evt_999",
	"event_type": "entry",
	"timestamp": "2025-01-15T10:35:00Z",
	"vehicle": {
		"vehicle_id": "veh_456",
		"vehicle_number": "KA-01-AB-1234",
		"driver_name": "John Doe"
	},
	"geofence": {
		"geofence_id": "geo_123",
		"geofence_name": "Downtown Delivery Zone",
		"category": "delivery_zone"
	},
	"location": {
		"latitude": 37.7849,
		"longitude": -122.4194
	}
}
```
