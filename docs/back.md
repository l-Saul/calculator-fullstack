# Backend decisions

The API lives in `apps/api-calculator`. Decisions shared with the web app are in [shared.md](shared.md).

### Standard library only

Routing, JSON and logging come from `net/http`, `encoding/json/v2` and `log/slog`. Since Go 1.22, `http.ServeMux` matches methods and path patterns, so a router library adds nothing. No third-party dependency means nothing to audit or keep up to date.

### A small, stateless service

The API only answers calculations. It keeps no state, calls no other service and does not serve the web app, so it can be scaled, restarted or deployed on its own. It has its own image, a distroless static binary of about 15 MB that runs as non-root.

### Domain separated from HTTP

`internal/calculator` holds the arithmetic and knows nothing about HTTP. `internal/httpapi` decodes requests, calls `calculator.Calculate` and writes responses. The math is tested with plain function calls, and only the HTTP layer decides which status an error becomes.

### One file per operation

Each operation is a type in its own file, such as `add.go` or `sqrt.go`, that implements `Operation` and embeds `binary` or `unary` to declare how many operands it takes. `Operations()` lists them and the router gives each its own route, such as `/api/v1/add`. Adding an operation means one new file and one line in that list.

### Results rounded to 15 significant digits

Binary floating point turns `0.1 + 0.2` into `0.30000000000000004`. Fifteen digits is the precision float64 keeps for any decimal number, so rounding to it removes that noise while 16 and 17 digit results lose only their last digits. Negative zero becomes zero, and a result outside the float64 range is an error instead of infinity.

### Rules of the optional operations

`power` treats zero to a negative exponent as a division by zero, and a negative base with a fractional exponent as not a real number. `sqrt` rejects negative numbers the same way. `percentage` is `a` percent of `b` and divides before it multiplies, so `10%` of `1e308` does not overflow halfway.

### Strict request validation

Operations accept only `POST`, `Content-Type: application/json` and a single JSON object of at most 1 KiB with the numeric fields `a` and `b`, or only `a` for the square root. `encoding/json/v2` matches field names exactly and rejects duplicates, unknown fields, invalid UTF-8 and data after the object. A path that is not canonical, such as `/api/v1//add`, gets a JSON 404 instead of the HTML redirect `net/http` would send.

### One error format, 400 or 422

Every error is `{"error": {"code", "message"}}`, where `code` is stable for programs and `message` is for people. A malformed request returns 400, and a valid request whose numbers have no result, such as a division by zero, returns 422. Functions return plain `error` values, and `writeFailure` is the only place that turns them into responses, so anything unknown becomes a 500 without internal details.

### Production behavior

The server has read, write and idle timeouts, finishes running requests on SIGTERM before it stops, and turns a panic into a JSON 500 that is still logged. Logs are JSON lines with method, path, status and duration. Every JSON response carries `X-Content-Type-Options: nosniff`, and routes are versioned under `/api/v1/`.

### Tests

Tests sit next to the code in external test packages, so they use only the exported API, as a client would. Each operation has a few anchor examples and its own edge cases, and `FuzzArithmeticLaws` checks laws such as `a + b = b + a`, `(a / b) * b = a` and `a ^ 0.5 = sqrt(a)` on hundreds of number pairs instead of values computed like the code. `FuzzOperationRequests` sends generated bodies and requires valid JSON and an expected status, never a 500. A Python mutation script injected 50 realistic bugs one at a time, and the suite caught all of them.
