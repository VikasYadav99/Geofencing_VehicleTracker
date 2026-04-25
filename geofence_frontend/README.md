# Geofencing Frontend Dashboard

React + Vite frontend for your geofencing backend and realtime alert service.

## Features

- Geofence creation using map click points
- Geofence listing with category filter
- Vehicle registration and listing
- Vehicle location update flow (integrated with map point picking)
- Current geofence status lookup for selected vehicle
- Alert rule configuration and listing
- Violation history with filters (vehicle, geofence, time window, limit)
- Realtime alerts feed via WebSocket
- Responsive dashboard UI with loading and toast feedback

## Dashboard Screenshots

![Dashboard View 1](images/image1.png)

![Dashboard View 2](images/image2.png)

![Dashboard View 3](images/image3.png)

## API Integrations

### Backend service (Go app)

- POST `/geofences`
- GET `/geofences`
- POST `/vehicles`
- GET `/vehicles`
- POST `/vehicle/location`
- GET `/vehicles/location/:vehicle_id`
- POST `/alerts/configure`
- GET `/alerts`
- GET `/violations/history`

### Alert app service

- GET `/alerts/recent`
- WS `/ws/alerts`

## Environment variables

Copy `.env.example` to `.env` and edit as needed.

```bash
cp .env.example .env
```

Defaults are tuned for local development with Vite proxies:

- `VITE_BACKEND_BASE_URL=/api` (proxied to `http://localhost:8080`)
- `VITE_ALERT_BASE_URL=/alerts-api` (proxied to `http://localhost:8081`)
- `VITE_ALERT_WS_URL` can be left empty; websocket URL is auto-derived from `VITE_ALERT_BASE_URL`

For deployment (for example on Vercel), set:

- `VITE_BACKEND_BASE_URL=https://<your-backend-domain>`
- `VITE_ALERT_BASE_URL=https://<your-alert-domain-or-same-domain>`
- `VITE_ALERT_WS_URL=wss://<your-alert-domain>/ws/alerts` (optional; auto-derived if omitted)

## Run locally

```bash
npm install
npm run dev
```

## Production build

```bash
npm run build
npm run preview
```

## Notes

- Your backend route for location updates is `POST /vehicle/location` (singular), and this UI is configured accordingly.
- If browser requests fail due to CORS in non-proxy deployments, enable CORS in backend services or serve frontend and APIs behind the same origin.
