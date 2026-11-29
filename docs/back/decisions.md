# Backend decisions

The API lives in `apps/api-calculator`. Decisions that affect both apps are in [shared decisions](../shared/decisions.md).

### Only the Go standard library

Routing, JSON and logging are covered by `net/http`, `encoding/json` and `log/slog`. Since Go 1.22, `http.ServeMux` matches methods and path patterns such as `GET /healthz`, which removes the main reason to add a router library. The API has no third-party dependency, so there is nothing to download for it and no external version to keep up to date.

### A small, stateless service

The API only answers API requests. It keeps no state between requests, calls no other service and does not serve the web app. Every request carries both numbers, and the answer depends only on them. Any number of copies can run behind a load balancer, and a restart loses nothing.

### Its own image

The API has its own Dockerfile in `apps/api-calculator`. The build stage compiles a static binary, and the runtime stage is a distroless image with no shell or build tools that runs as a non-root user and weighs about 15 MB. The service can be built, deployed and scaled without the web app.

### One file per operation

Each operation lives in its own file in `internal/calculator`, such as `add.go` or `sqrt.go`, as a type that implements `Operation`. `Operations()` lists them, and the router gives each one its own route named after it, such as `/api/v1/add`. Adding an operation means adding one file and one line to that list, with no change to the HTTP layer. The power, square root and percentage operations were added this way, without touching the router.

### Arity through embedding

The square root takes one number and every other operation takes two. Each operation embeds `binary` or `unary`, which provides its `Arity` method, so the rule is written once instead of in seven files. The request decoder reads the arity to require `b` for binary operations and to reject a `b` sent to the square root. `Apply` receives an `Operands` struct, so each operation reads `operands.A` and `operands.B` by name.

### Rules of the optional operations

`power` raises `a` to the exponent `b`. Zero to a negative exponent means dividing by zero and returns `division_by_zero`. A negative base with a fractional exponent, such as `(-8)^0.5`, has no real result and returns `not_a_real_number`, and so does the square root of a negative number. `percentage` is `a` percent of `b`, so `20` and `150` give `30`. It divides before multiplying, so `10` percent of `1e308` returns `1e307` instead of overflowing in the middle of the calculation.

### The math does not know about HTTP

Package `calculator` receives numbers and returns a result or an error. Package `httpapi` reads the request, calls `calculator.Calculate`, and turns the result into a response. A division by zero is `ErrDivisionByZero` in `calculator`, and only `httpapi` decides it becomes a 422. The arithmetic is tested with plain function calls, without building requests.

### Results are rounded to 15 significant digits

Binary floating point turns 0.1 + 0.2 into 0.30000000000000004. Fifteen significant digits is the precision float64 keeps for every decimal number, so `Calculate` rounds to it and 0.1 + 0.2 returns 0.3. Results that need 16 or 17 digits lose the last ones, as in 1 / 3 returning 0.333333333333333, which is what a calculator display shows anyway. Negative zero also becomes zero, so `0 * -5` never answers `-0`.

### Results outside the float64 range are errors

A sum or product above about 1.8e308 becomes infinity in Go, and JSON cannot represent it. `Calculate` returns `ErrResultOutOfRange` instead, and the API sends it as a 422 with the code `result_out_of_range`.

### Strict request validation

An operation accepts only `POST` with `Content-Type: application/json` and a body that is a single JSON object with the numeric fields `a` and `b`, or only `a` for the square root. Missing, null or non-numeric values, unknown fields, a `b` sent to the square root, a second object after the first, and bodies over 1 KiB are all rejected, each with its own code. The handler never has to guess what a malformed request meant, and the client is told exactly what to fix.

### 400 for malformed requests, 422 for impossible calculations

A request that is not valid JSON or has wrong fields returns 400. A well-formed request whose numbers have no valid result, such as a division by zero, returns 422. A client can tell "fix the request" apart from "the math has no answer" by the status alone, and the `code` field gives the exact reason.

### Versioned routes

Every operation lives under `/api/v1/`. A future breaking change can be published as `/api/v2/` next to the current routes, so existing clients keep working.

### Code under internal

Everything except `main` lives in `internal/`. Go blocks imports of these packages from outside the module, so the only public surface of the service is its HTTP API.

### Object orientation in Go

Go has no classes and no inheritance. Structs with methods play the role of classes, interfaces give polymorphism, and embedding reuses behavior. Each operation is a struct that implements `Operation`, so the router and `Calculate` work with any of them, and embeds `binary` or `unary` to inherit its arity. Each middleware is a struct that implements `http.Handler`, `Server` owns the server lifecycle, and `statusRecorder` embeds `http.ResponseWriter` to change only `WriteHeader`.

### No anonymous functions

Middlewares are types instead of closures, and the server goroutine starts a named method, `Server.listen`. Even `recover` runs inside a named method, `panicRecoverer.handlePanic`, called with `defer`. Table-driven tests follow the same rule. The test case type gets a `run(t *testing.T)` method and the loop calls `t.Run(tc.name, tc.run)`.

### One format for every error

Every error response has the body `{"error": {"code": "...", "message": "..."}}`. `code` is stable and meant for program logic, `message` is meant for people. The web app reads errors in one place and decides what to show based on `code`, never on the text.

### Every unknown path returns JSON

The router ends with a catch-all route that answers 404 in the standard error format. Without it, `net/http` would answer a mistyped path with plain text, and a client parsing JSON would fail on it. The health check follows the same rule and answers 405 in JSON to any method other than `GET`.

### A panic becomes a JSON 500

`net/http` already keeps the server alive when a handler panics, but it closes the connection without a response. `panicRecoverer` sends the usual error body with status 500 and logs the panic. The request logger wraps it from the outside, so the failed request still shows up in the logs with status 500.

### Graceful shutdown and timeouts

On Ctrl+C, or when Docker sends SIGTERM, the server stops accepting connections and gives running requests up to 10 seconds to finish. The `http.Server` also has read, write and idle timeouts, so a slow client cannot hold a connection open forever.

### Settings come from environment variables

`PORT` sets the port and defaults to 7341. Local development needs no variable at all, and an orchestrator can move the service to another port without a rebuild.

### Structured logs

Logs are JSON lines written by `log/slog`, with one line per request holding method, path, status and duration. Tools that read container logs can filter by any of these fields without parsing free text.

### Tests in their own folder

Tests live in `apps/api-calculator/tests/`, with one folder per package. They import the packages like any other code, so they use only what is exported, and the API tests send requests through `NewRouter` the same way a client does. Go usually keeps tests next to the code. Here the separate folder keeps the suite in one place and focused on behavior instead of internals. Coverage is measured with `-coverpkg=./internal/...`, because the tests live outside the packages they cover.

### Tests without a running server

Tests use only `testing` and `net/http/httptest`. Handlers are called with a response recorder, so the suite runs in under a second and needs no open port. Every error the API can return has at least one test, and success cases compare the raw body, so a detail like `-0` instead of `0` is caught.
