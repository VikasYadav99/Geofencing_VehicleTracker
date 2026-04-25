FROM golang:1.25-bookworm AS builder

WORKDIR /src

# Cache module downloads for each Go module.
COPY geofence_backend/go.mod geofence_backend/go.sum ./geofence_backend/
COPY alert_app/go.mod alert_app/go.sum ./alert_app/

RUN --mount=type=cache,target=/go/pkg/mod \
    cd geofence_backend && go mod download
RUN --mount=type=cache,target=/go/pkg/mod \
    cd alert_app && go mod download

COPY geofence_backend ./geofence_backend
COPY alert_app ./alert_app

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    cd geofence_backend && CGO_ENABLED=0 GOOS=linux go build -o /out/geofence_backend .
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    cd alert_app && CGO_ENABLED=0 GOOS=linux go build -o /out/alert_app .

FROM debian:bookworm-slim

RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app

COPY --from=builder /out/geofence_backend /app/geofence_backend
COPY --from=builder /out/alert_app /app/alert_app
COPY start-services.sh /app/start-services.sh

RUN chmod +x /app/start-services.sh

# Service ports: geofence_backend=8080, alert_app=8081
EXPOSE 8080 8081

ENV HTTP_PORT=8081 \
    DB_USER=postgres \
    DB_PASSWORD=postgres \
    DB_NAME=geofence_db \
    DB_HOST=postgres \
    DB_PORT=5432 \
    KAFKA_BROKERS=kafka:9092 \
    KAFKA_TOPIC=geofence-events \
    KAFKA_GROUP_ID=alert-app-consumer

ENTRYPOINT ["/app/start-services.sh"]
