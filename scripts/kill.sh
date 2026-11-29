#!/usr/bin/env bash
#
# Stops everything the make commands start: the make dev and make docker
# instances, the Docker services, and API or Vite processes left on the
# dev ports. Only processes that belong to this repository are stopped.

set -euo pipefail
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

WEB_PORT="${WEB_PORT:-7340}"
API_PORT="${API_PORT:-7341}"

main() {
  stop_instance "$RUN_DIR/dev.pid" "scripts/dev.sh"
  stop_instance "$RUN_DIR/docker.pid" "scripts/docker.sh"
  stop_docker_services
  stop_leftover_processes "$API_PORT"
  stop_leftover_processes "$WEB_PORT"
  report_foreign_process "$API_PORT"
  report_foreign_process "$WEB_PORT"
  echo "Everything is stopped."
}

stop_docker_services() {
  if ! docker info >/dev/null 2>&1; then
    return
  fi
  if [ -n "$(compose ps --all --quiet)" ]; then
    echo "Stopping Docker services..."
    stop_services
  fi
}

report_foreign_process() {
  local port="$1"
  local pid

  for pid in $(lsof -tiTCP:"$port" -sTCP:LISTEN 2>/dev/null || true); do
    echo "Port $port is used by PID $pid, which is outside this repository. Leaving it running."
  done
}

main "$@"
