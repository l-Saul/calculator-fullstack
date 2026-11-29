#!/usr/bin/env bash
#
# Rebuilds both images, starts the API and web services with Docker Compose
# and prints the links once they answer. An instance already running in
# another terminal is stopped first, so the command also works as a
# restart. Ctrl+C stops the services. The default ports are 7342 for the
# web app and 7343 for the API, so it can run next to "make dev".

set -euo pipefail
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

export DOCKER_WEB_PORT="${DOCKER_WEB_PORT:-7342}"
export DOCKER_API_PORT="${DOCKER_API_PORT:-7343}"
PID_FILE="$RUN_DIR/docker.pid"

LOGS_PID=""

main() {
  require_docker
  replace_running_instance "$PID_FILE" "scripts/docker.sh"
  trap stop_on_interrupt INT TERM
  trap stop_all EXIT

  stop_services
  require_free_port "$DOCKER_WEB_PORT" "DOCKER_WEB_PORT"
  require_free_port "$DOCKER_API_PORT" "DOCKER_API_PORT"

  echo "Building images and starting services..."
  compose up --build --detach
  wait_until_ready "API" "http://localhost:$DOCKER_API_PORT/healthz" services_are_running
  wait_until_ready "Web app" "http://localhost:$DOCKER_WEB_PORT" services_are_running

  print_links
  follow_logs
}

services_are_running() {
  local running
  running="$(compose ps --status running --services)"
  grep -qx "api" <<<"$running" && grep -qx "web" <<<"$running"
}

print_links() {
  cat <<EOF

  Calculator is running in Docker

    App      http://localhost:$DOCKER_WEB_PORT
    API      http://localhost:$DOCKER_API_PORT
    Health   http://localhost:$DOCKER_API_PORT/healthz

  Press Ctrl+C to stop.

EOF
}

# The logs run in the background and the script polls the services, so
# Ctrl+C and a restart from another terminal are handled within a second.
follow_logs() {
  compose logs --follow &
  LOGS_PID=$!

  while services_are_running; do
    sleep 1
  done
  fail "A service stopped. See the logs above."
}

stop_on_interrupt() {
  stop_all
  echo "Stopped."
  exit 0
}

stop_all() {
  trap - INT TERM EXIT
  stop_services
  stop_process "$LOGS_PID"
  release_instance "$PID_FILE"
}

main "$@"
