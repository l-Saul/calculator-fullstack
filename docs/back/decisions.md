# Backend decisions

The API lives in `apps/api-calculator`. Decisions that affect both apps are in [shared decisions](../shared/decisions.md).

### Only the Go standard library

Routing, JSON and logging are covered by `net/http`, `encoding/json/v2` and `log/slog`. Since Go 1.22, `http.ServeMux` matches methods and path patterns such as `GET /healthz`, which removes the main reason to add a router library. The API has no third-party dependency, so there is nothing to download for it and no external version to keep up to date.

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

### encoding/json/v2 for request bodies

The first version decoded with `encoding/json`, and testing the running server showed two gaps. It matches field names without regard to case, so `{"A": 1, "B": 2}` was accepted, and with a repeated field it silently kept the last value, so `{"a": 1, "a": 5, "b": 2}` returned 7. `encoding/json/v2`, stable in the standard library since Go 1.27, matches names exactly and rejects duplicate names, invalid UTF-8 and data after the object by default. Its errors are typed and carry a JSON pointer such as `/a`, so the API names the wrong field without parsing error text.

### Canonical paths only

`net/http` answers a path such as `/api/v1//add` or `/api/v1/../v1/add` with a redirect and an HTML body. A guard in front of the router answers these paths with the standard JSON 404 instead, so every response of the API stays JSON and a client never follows a redirect it did not expect.

### 400 for malformed requests, 422 for impossible calculations

A request that is not valid JSON or has wrong fields returns 400. A well-formed request whose numbers have no valid result, such as a division by zero, returns 422. A client can tell "fix the request" apart from "the math has no answer" by the status alone, and the `code` field gives the exact reason.

### Versioned routes

Every operation lives under `/api/v1/`. A future breaking change can be published as `/api/v2/` next to the current routes, so existing clients keep working.

### Code under internal

Everything except `main` lives in `internal/`. Go blocks imports of these packages from outside the module, so the only public surface of the service is its HTTP API.

### Object orientation in Go

Go has no classes and no inheritance. Structs with methods play the role of classes, interfaces give polymorphism, and embedding reuses behavior. Each operation is a struct that implements `Operation`, so the router and `Calculate` work with any of them, and embeds `binary` or `unary` to inherit its arity. Each middleware is a struct that implements `http.Handler`, `Server` owns the server lifecycle, and `statusRecorder` embeds `http.ResponseWriter` to change only `WriteHeader`. Its `Unwrap` method lets `http.ResponseController` reach the original writer, so features such as Flush keep working behind the middleware.

### No anonymous functions

Middlewares are types instead of closures, and the server goroutine starts a named method, `Server.listen`. Even `recover` runs inside a named method, `panicRecoverer.handlePanic`, called with `defer`. Table-driven tests follow the same rule. The test case type gets a `run(t *testing.T)` method and the loop calls `t.Run(tc.name, tc.run)`.

### Errors stay errors until the response

Every function returns a plain `error`, as Go code expects. Request problems are an `apiError`, which carries its HTTP status and code, and calculation problems are the sentinel errors of `calculator`. `writeFailure` is the only place that turns an error into a response. It keeps the status of an `apiError`, maps known calculation errors to 422, and sends anything else as a 500 without internal details. Adding a new error means adding one line to `calculationErrors`, and no handler changes.

### JSON responses are marked nosniff

Every JSON response carries `X-Content-Type-Options: nosniff`. A browser then never guesses another type for the body and never runs it as a script, even if a message echoes text from the request.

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

### Black-box tests next to the code

Each test file sits next to the file it tests, as Go expects, such as `add.go` and `add_test.go`. The tests use the external test package, such as `package calculator_test`, so they see only what is exported and the API tests send requests through `NewRouter` the same way a client does. The middleware constructors stay unexported, and `export_test.go` exposes them to the tests only, since files ending in `_test.go` are left out of normal builds. A Go reviewer finds each test where it is expected. Coverage is measured with `-coverpkg=./internal/...`, because the HTTP tests also exercise the calculator package and Go only counts a package's own tests by default.

### Tests without a running server

Tests use only `testing` and `net/http/httptest`. Handlers are called with a response recorder, so the suite runs in about a second and needs no open port. The only exception is the graceful shutdown test, which starts the real server on a free port, begins a slow request, sends the stop signal, and requires the request to finish with 200. Every error the API can return has at least one test, and success cases compare the raw body, so a detail like `-0` instead of `0` is caught.

### Laws of arithmetic instead of only examples

Hand-picked examples only prove the cases someone thought of, and an expected value computed with the same formula as the code proves nothing. `FuzzArithmeticLaws` checks rules that hold for any correct calculator on every pair from a sample grid of signs, zeros, inexact decimals and magnitudes up to the float64 limit. These include `a + b = b + a`, `a - b = -(b - a)`, `a * 1 = a`, `(a / b) * b = a`, `a ^ 2 = a * a`, `a ^ -1 = 1 / a`, `a ^ 0.5 = sqrt(a)`, `sqrt(a * a) = |a|` and `a% of b = b% of a`, plus the sign rule of multiplication and division. Each operation keeps a few anchor examples and the cases that are its own rules, such as division by zero or a negative base with a fractional exponent. Laws that compare inexact results accept a relative difference of 1e-12, far above what rounding to 15 digits adds, and numbers below 1e-290 are skipped because float64 itself keeps fewer digits there.

### Tests are checked against real bugs

The suite was measured by injecting 50 realistic bugs, one at a time, such as a swapped operand, a removed zero check, rounding to 17 digits, a missing header or a shutdown that cuts running requests. All 50 are caught. The same run showed which tests caught nothing new, and those were removed. Some tests only restated the implementation, such as one that read the expected routes from the same list the router uses. Others repeated the arithmetic at the HTTP layer. The laws alone catch 20 of the 25 bugs in the arithmetic. The other 5 are rounding, route names and arity, which the example and HTTP tests cover.

### Fuzzing the request handling

`FuzzOperationRequests` sends generated bodies to every operation and requires a valid JSON answer with an expected status, never a 500. Its seed inputs run with every `go test`. Running `go test -fuzz=FuzzOperationRequests ./internal/httpapi` makes Go generate new inputs. A 60 second run executed over a million bodies without a failure. The fuzz target is a named function, like every other function in the API.
