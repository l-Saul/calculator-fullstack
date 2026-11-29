#!/usr/bin/env bash
#
# Runs the tests of both apps with coverage and writes an HTML report for
# each.

set -euo pipefail
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

main() {
  api_coverage
  web_coverage

  cat <<EOF

  Coverage reports

    API      apps/api-calculator/coverage.html
    Web app  apps/web-calculator/coverage/index.html

EOF
}

api_coverage() {
  echo "==> API"
  cd "$API_DIR"
  go test -coverprofile=coverage.out ./internal/...
  go tool cover -func=coverage.out
  go tool cover -html=coverage.out -o coverage.html
}

web_coverage() {
  echo "==> Web app"
  cd "$WEB_DIR"
  npm run coverage
}

main "$@"
