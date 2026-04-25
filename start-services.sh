#!/usr/bin/env bash
set -euo pipefail

/app/geofence_backend &
backend_pid=$!

(
  cd /app/alert_app
  /app/alert_app
) &
alert_pid=$!

shutdown() {
  kill -TERM "$backend_pid" "$alert_pid" 2>/dev/null || true
  wait "$backend_pid" "$alert_pid" 2>/dev/null || true
}

trap shutdown SIGINT SIGTERM

wait -n "$backend_pid" "$alert_pid"
exit_code=$?
shutdown
exit "$exit_code"
