#!/usr/bin/env bash
#
# Runs every quality check of both apps and stops at the first failure.

set -euo pipefail
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

main() {
  check_api
  check_web
  echo
  echo "All checks passed."
}

check_api() {
  echo "==> API"
  cd "$API_DIR"

  local unformatted
  unformatted="$(gofmt -l .)"
  if [ -n "$unformatted" ]; then
    fail "Files not formatted with gofmt:
$unformatted"
  fi

  go vet ./...
  go test ./...
}

check_web() {
  echo "==> Web app"
  cd "$WEB_DIR"

  npm run lint
  npm run typecheck
  npm test
  npm run build
}

main "$@"
