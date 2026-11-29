# Backend decisions

The API lives in `apps/api-calculator`. Decisions that affect both apps are in [shared decisions](../shared/decisions.md).

### Only the Go standard library

Routing, JSON and logging are covered by `net/http`, `encoding/json` and `log/slog`. Since Go 1.22, `http.ServeMux` matches methods and path patterns such as `GET /healthz`, which removes the main reason to add a router library. The API has no third-party dependency, so there is nothing to download for it and no external version to keep up to date.

### The math does not know about HTTP

Package `calculator` receives numbers and returns a result or an error. Package `httpapi` reads the request, calls `calculator`, and turns the result into a response. A division by zero, for example, is an error from `calculator`, and only `httpapi` decides which HTTP status it becomes. The arithmetic rules can then be tested with plain function calls, without building requests.

### Object orientation in Go

Go has no classes and no inheritance. Structs with methods play the role of classes, interfaces give polymorphism, and embedding reuses behavior. In this project each middleware is a struct that implements `http.Handler`, `Server` owns the server lifecycle, and `statusRecorder` embeds `http.ResponseWriter` to change only `WriteHeader`. Each piece has a name, its dependencies are visible in its fields, and it can be tested alone.

### No anonymous functions

Middlewares are types instead of closures, and the server goroutine starts a named method, `Server.listen`. Even `recover` runs inside a named method, `panicRecoverer.handlePanic`, called with `defer`. Table-driven tests follow the same rule. The test case type gets a `run(t *testing.T)` method and the loop calls `t.Run(tc.name, tc.run)`.

### Code under internal

Everything except `main` lives in `internal/`. Go blocks imports of these packages from outside the module, so the only public surface of the service is its HTTP API.

### One format for every error

Every error response has the body `{"error": {"code": "...", "message": "..."}}`. `code` is stable and meant for program logic, `message` is meant for people. The web app reads errors in one place and decides what to show based on `code`, never on the text.

### Unknown API paths return JSON

In Docker the server also serves the web app at `/`. Without a rule for `/api/`, a mistyped API path would return `index.html` with status 200, and the web app would fail to parse it as JSON. The `/api/` route answers with a JSON 404 in the standard error format instead.

### A panic becomes a JSON 500

`net/http` already keeps the server alive when a handler panics, but it closes the connection without a response. `panicRecoverer` sends the usual error body with status 500 and logs the panic. The request logger wraps it from the outside, so the failed request still shows up in the logs with status 500.

### Graceful shutdown and timeouts

On Ctrl+C, or when Docker sends SIGTERM, the server stops accepting connections and gives running requests up to 10 seconds to finish. The `http.Server` also has read, write and idle timeouts, so a slow client cannot hold a connection open forever.

### Settings come from environment variables

`PORT` sets the port (default 7341) and `STATIC_DIR` points to the built web app. Local development needs no variable at all, and the Dockerfile sets both for the image.

### Structured logs

Logs are JSON lines written by `log/slog`, with one line per request holding method, path, status and duration. Tools that read container logs can filter by any of these fields without parsing free text.

### Tests without a running server

Tests use only `testing` and `net/http/httptest`. Handlers are called directly with a response recorder, so tests run in milliseconds and need no open port. Behavior the web app depends on, like the error format and the JSON 404, has its own test.
