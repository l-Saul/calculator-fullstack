#!/usr/bin/env bash
#
# Starts the API and the web app locally with hot reload and prints their
# links once both answer. An instance already running in another terminal
# is stopped first, so the command also works as a restart. Ctrl+C stops
# both apps.

set -euo pipefail
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

WEB_PORT="${WEB_PORT:-7340}"
API_PORT="${API_PORT:-7341}"
PID_FILE="$RUN_DIR/dev.pid"

API_PID=""
WEB_PID=""

main() {
  require_dependencies
  replace_running_instance "$PID_FILE" "scripts/dev.sh"
  trap stop_on_interrupt INT TERM
  trap stop_all EXIT

  require_free_port "$API_PORT" "API_PORT"
  require_free_port "$WEB_PORT" "WEB_PORT"

  start_api
  start_web
  wait_until_ready "API" "http://localhost:$API_PORT/healthz" api_is_running
  wait_until_ready "Web app" "http://localhost:$WEB_PORT" web_is_running

  print_links
  watch_processes
}

require_dependencies() {
  if [ ! -d "$WEB_DIR/node_modules" ]; then
    fail "Dependencies are missing. Run 'make install' first."
  fi
}

start_api() {
  echo "Building API..."
  (cd "$API_DIR" && go build -o bin/api ./cmd/api)

  echo "Starting API on port $API_PORT..."
  PORT="$API_PORT" "$API_DIR/bin/api" &
  API_PID=$!
}

# exec makes WEB_PID the Vite process itself. The warn log level hides the
# Vite banner, so the links printed by this script are the only ones.
start_web() {
  echo "Starting web app on port $WEB_PORT..."
  (cd "$WEB_DIR" && WEB_PORT="$WEB_PORT" API_PORT="$API_PORT" \
    exec ./node_modules/.bin/vite --logLevel warn --clearScreen false) &
  WEB_PID=$!
}

api_is_running() {
  kill -0 "$API_PID" 2>/dev/null
}

web_is_running() {
  kill -0 "$WEB_PID" 2>/dev/null
}

print_links() {
  cat <<EOF

  Calculator is running

    App      http://localhost:$WEB_PORT
    API      http://localhost:$API_PORT
    Health   http://localhost:$API_PORT/healthz

  Press Ctrl+C to stop.

EOF
}

watch_processes() {
  while api_is_running && web_is_running; do
    sleep 1
  done
  fail "A process stopped unexpectedly. See the messages above."
}

stop_on_interrupt() {
  stop_all
  echo "Stopped."
  exit 0
}

# Clears the traps first, so stopping never runs twice.
stop_all() {
  trap - INT TERM EXIT
  stop_process "$WEB_PID"
  stop_process "$API_PID"
  release_instance "$PID_FILE"
}

main "$@"
