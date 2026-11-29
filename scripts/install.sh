#!/usr/bin/env bash
#
# Checks the tools the project needs and downloads every dependency. Go
# 1.27 is required because the API decodes requests with encoding/json/v2.

set -euo pipefail
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

main() {
  check_go
  check_node
  require_command curl "curl is missing. make dev uses it to wait for the apps to start."
  require_command lsof "lsof is missing. make dev uses it to check the ports."

  echo "Downloading API dependencies..."
  (cd "$API_DIR" && go mod download)
  echo "Installing web app dependencies..."
  (cd "$WEB_DIR" && npm ci --no-audit --no-fund)

  echo
  echo "Ready. Run 'make dev' to start the app."
}

check_go() {
  require_command go "Go is missing. Install Go 1.27 or newer from https://go.dev/dl"

  local version major minor
  version="$(cd "$ROOT_DIR" && go env GOVERSION)"
  IFS=. read -r major minor _ <<<"${version#go}"
  minor="${minor%%[!0-9]*}"

  if (( major < 1 || (major == 1 && minor < 27) )); then
    fail "$version is too old. Install Go 1.27 or newer from https://go.dev/dl"
  fi
}

check_node() {
  require_command node "Node.js is missing. Install Node.js 22.12 or newer from https://nodejs.org"
  require_command npm "npm is missing. It comes with Node.js, from https://nodejs.org"

  local version major minor
  version="$(node -p 'process.versions.node')"
  IFS=. read -r major minor _ <<<"$version"

  if (( major < 22 || (major == 22 && minor < 12) )); then
    fail "Node.js $version is too old. Install Node.js 22.12 or newer from https://nodejs.org"
  fi
}

main "$@"
