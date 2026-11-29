#!/usr/bin/env bash
#
# Shared paths and helpers for the scripts in this folder. Meant to be
# sourced, not run.

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
API_DIR="$ROOT_DIR/apps/api-calculator"
WEB_DIR="$ROOT_DIR/apps/web-calculator"
RUN_DIR="$ROOT_DIR/.run"
STARTUP_TIMEOUT_SECONDS=60
STOP_TIMEOUT_SECONDS=20

fail() {
  echo "$1" >&2
  exit 1
}

require_command() {
  local name="$1"
  local message="$2"

  if ! command -v "$name" >/dev/null 2>&1; then
    fail "$message"
  fi
}

require_docker() {
  if ! docker info >/dev/null 2>&1; then
    fail "Docker is not running. Start Docker and try again."
  fi
}

require_free_port() {
  local port="$1"
  local variable="$2"

  if lsof -iTCP:"$port" -sTCP:LISTEN >/dev/null 2>&1; then
    fail "Port $port is already in use. Free it or run the command again with $variable=<other port>."
  fi
}

# Stops the instance recorded in pid_file. The PID is trusted only while
# its process is still script_name, so a PID reused by another program is
# never killed.
stop_instance() {
  local pid_file="$1"
  local script_name="$2"

  if [ ! -f "$pid_file" ]; then
    return
  fi

  local pid
  pid="$(cat "$pid_file")"
  if ps -p "$pid" -o command= 2>/dev/null | grep -q "$script_name"; then
    echo "Stopping the running $script_name..."
    kill "$pid"
    wait_for_exit "$pid"
  fi
  rm -f "$pid_file"
}

replace_running_instance() {
  local pid_file="$1"
  local script_name="$2"

  stop_instance "$pid_file" "$script_name"
  mkdir -p "$(dirname "$pid_file")"
  echo "$$" > "$pid_file"
}

compose() {
  docker compose --file "$ROOT_DIR/compose.yaml" "$@"
}

# compose down sends SIGTERM first, so the API shuts down gracefully before
# the containers are removed.
stop_services() {
  compose down --remove-orphans >/dev/null 2>&1 || true
}

release_instance() {
  local pid_file="$1"

  if [ -f "$pid_file" ] && [ "$(cat "$pid_file")" = "$$" ]; then
    rm -f "$pid_file"
  fi
}

wait_for_exit() {
  local pid="$1"
  local elapsed=0

  while kill -0 "$pid" 2>/dev/null; do
    if [ "$elapsed" -ge "$STOP_TIMEOUT_SECONDS" ]; then
      fail "The running instance did not stop. Stop it manually and try again."
    fi
    sleep 1
    elapsed=$((elapsed + 1))
  done
}

# Polls url once per second until it answers. is_running is the name of a
# function that reports whether the process being started is still alive,
# so a crash fails right away instead of waiting for the timeout.
wait_until_ready() {
  local name="$1"
  local url="$2"
  local is_running="$3"
  local elapsed=0

  until curl --silent --output /dev/null "$url"; do
    if ! "$is_running"; then
      fail "$name failed to start. See the messages above."
    fi
    if [ "$elapsed" -ge "$STARTUP_TIMEOUT_SECONDS" ]; then
      fail "$name did not start within $STARTUP_TIMEOUT_SECONDS seconds."
    fi
    sleep 1
    elapsed=$((elapsed + 1))
  done
}

stop_process() {
  local pid="$1"

  if [ -n "$pid" ] && kill -0 "$pid" 2>/dev/null; then
    kill "$pid" 2>/dev/null || true
    wait "$pid" 2>/dev/null || true
  fi
}

# Covers processes left behind when a terminal was closed before it could
# clean up. A process on the port is stopped only when its working
# directory is inside this repository, so other programs are never touched.
stop_leftover_processes() {
  local port="$1"
  local pid

  for pid in $(lsof -tiTCP:"$port" -sTCP:LISTEN 2>/dev/null || true); do
    if belongs_to_repository "$pid"; then
      echo "Stopping a leftover process on port $port..."
      kill "$pid"
      wait_for_exit "$pid"
    fi
  done
}

belongs_to_repository() {
  local working_dir
  working_dir="$(lsof -a -p "$1" -d cwd -Fn 2>/dev/null | sed -n 's/^n//p')"
  [ "$working_dir" = "$ROOT_DIR" ] || [[ "$working_dir" == "$ROOT_DIR/"* ]]
}
