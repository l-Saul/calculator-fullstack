#!/usr/bin/env bash
#
# Rebuilds the Docker image, replaces any running container and prints the
# link once the app answers. An instance already running in another
# terminal is stopped first, so the command also works as a restart.
# Ctrl+C stops the container. The default port is 7342, so it can run next
# to "make dev".

set -euo pipefail
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

DOCKER_PORT="${DOCKER_PORT:-7342}"
PID_FILE="$RUN_DIR/docker.pid"
IMAGE="calculator-fullstack"
CONTAINER_NAME="calculator-fullstack"
CONTAINER_PORT=7341

CONTAINER_ID=""
LOGS_PID=""

main() {
  require_docker
  replace_running_instance "$PID_FILE" "scripts/docker.sh"
  trap stop_on_interrupt INT TERM
  trap stop_all EXIT

  remove_leftover_container
  require_free_port "$DOCKER_PORT" "DOCKER_PORT"

  echo "Building image..."
  docker build --tag "$IMAGE" "$ROOT_DIR"

  echo "Starting container on port $DOCKER_PORT..."
  CONTAINER_ID="$(docker run --detach --name "$CONTAINER_NAME" \
    --publish "$DOCKER_PORT:$CONTAINER_PORT" "$IMAGE")"
  wait_until_ready "Container" "http://localhost:$DOCKER_PORT/healthz" container_is_running

  print_links
  follow_logs
}

# Covers a container started by hand or left behind by a run that was
# killed before it could clean up.
remove_leftover_container() {
  if docker container inspect "$CONTAINER_NAME" >/dev/null 2>&1; then
    echo "Removing a leftover container..."
    docker rm --force "$CONTAINER_NAME" >/dev/null
  fi
}

container_exists() {
  [ -n "$CONTAINER_ID" ] && docker container inspect "$CONTAINER_ID" >/dev/null 2>&1
}

container_is_running() {
  [ "$(docker container inspect --format '{{.State.Running}}' "$CONTAINER_ID" 2>/dev/null)" = "true" ]
}

print_links() {
  cat <<EOF

  Calculator is running in Docker

    App      http://localhost:$DOCKER_PORT
    Health   http://localhost:$DOCKER_PORT/healthz

  Press Ctrl+C to stop.

EOF
}

# The logs run in the background and the script polls the container, so
# Ctrl+C and a restart from another terminal are handled within a second.
follow_logs() {
  docker logs --follow "$CONTAINER_ID" &
  LOGS_PID=$!

  while container_is_running; do
    sleep 1
  done
  fail "The container stopped. See the logs above."
}

stop_on_interrupt() {
  stop_all
  echo "Stopped."
  exit 0
}

# docker stop sends SIGTERM first, so the API shuts down gracefully before
# the container is removed.
stop_all() {
  trap - INT TERM EXIT
  if container_exists; then
    docker stop "$CONTAINER_ID" >/dev/null
    docker rm "$CONTAINER_ID" >/dev/null
  fi
  stop_process "$LOGS_PID"
  release_instance "$PID_FILE"
}

main "$@"
