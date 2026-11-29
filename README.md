# Calculator Full Stack

A calculator with a Go REST API and a React + TypeScript web app. The web app sends each operation to the API, which validates the input and returns the result as JSON.

Status: the API and the web app are done and tested.

## Requirements

- Go 1.27 or newer
- Node.js 22.12 or newer, with npm
- make, curl and lsof, already present on macOS and most Linux distributions
- Docker, only for `make docker`

## Quick start

```bash
make install   # download every dependency, run once
make dev       # start the API and the web app
```

When both apps are ready, the terminal shows the links.

```
  Calculator is running

    App      http://localhost:7340
    API      http://localhost:7341
    Health   http://localhost:7341/healthz

  Press Ctrl+C to stop.
```

Running `make dev` again stops the running instance and starts a new one.

## Commands

Run `make` to list every command.

| Command | What it does |
| --- | --- |
| `make install` | Downloads every dependency of the API and the web app. |
| `make dev` | Starts or restarts both apps locally with hot reload. |
| `make docker` | Rebuilds both images and starts or restarts the services in Docker. App on http://localhost:7342, API on http://localhost:7343. |
| `make kill` | Stops everything started by `make dev` and `make docker`. |
| `make check` | Runs formatting, lint, type checks, tests and builds of both apps. |
| `make coverage` | Generates the HTML coverage reports of both apps. |
| `make production` | Releases the `dev` branch to `main` after every check and a confirmation. |

Ports can be changed per run, as in `make dev WEB_PORT=9000 API_PORT=9001` or `make docker DOCKER_WEB_PORT=9002 DOCKER_API_PORT=9003`.

## Running each app on its own

API, on http://localhost:7341

```bash
cd apps/api-calculator
go run ./cmd/api
```

Web app, on http://localhost:7340. It forwards `/api` calls to the API on port 7341.

```bash
cd apps/web-calculator
npm run dev
```

## Docker

The API and the web app are separate services, each with its own Dockerfile. `compose.yaml` runs them together.

| Service | Image | Port | What it does |
| --- | --- | --- | --- |
| `web` | nginx | http://localhost:7342 | Serves the web app and forwards `/api` to the API. |
| `api` | distroless | http://localhost:7343 | Answers the API. Published so it can be called directly. |

`make docker` builds both images, starts the services and prints the links. Without make, use Docker Compose.

```bash
docker compose up --build
```

Each service can also be built on its own.

```bash
docker build -t calculator-api apps/api-calculator
docker build -t calculator-web apps/web-calculator
```

## Tests and coverage

`make check` runs every test of both apps. `make coverage` writes an HTML report for each app, at `apps/api-calculator/coverage.html` and `apps/web-calculator/coverage/index.html`, and prints the API coverage per function. The commands below do the same for one app at a time.

The API tests sit next to the code they test, as in `internal/calculator/add_test.go`. Each operation has a few anchor examples and its own rules, `FuzzArithmeticLaws` checks laws such as `a + b = b + a` and `(a / b) * b = a` on hundreds of number pairs, and the HTTP tests cover every route and every error the API can return.

```bash
cd apps/api-calculator
go test -coverpkg=./internal/... -coverprofile=coverage.out ./internal/... && go tool cover -func=coverage.out
go test -run='^$' -fuzz=FuzzArithmeticLaws -fuzztime=60s ./internal/calculator
go test -run='^$' -fuzz=FuzzOperationRequests -fuzztime=60s ./internal/httpapi
go tool cover -html=coverage.out -o coverage.html
```

The web app tests sit next to their files, as in `src/components/Calculator.test.tsx`. They use a fake API service to check the screen, including invalid input, API errors, the loading state and answers that arrive after the numbers changed.

```bash
cd apps/web-calculator
npm test
npm run coverage   # summary in the terminal, full report in coverage/index.html
```

## API

Each operation has its own route. It takes `POST` with `Content-Type: application/json` and a body with two numbers, `a` and `b`. The square root takes only `a`.

| Method | Route | Returns |
| --- | --- | --- |
| POST | `/api/v1/add` | `a + b` |
| POST | `/api/v1/subtract` | `a - b` |
| POST | `/api/v1/multiply` | `a * b` |
| POST | `/api/v1/divide` | `a / b` |
| POST | `/api/v1/power` | `a` raised to the power `b` |
| POST | `/api/v1/sqrt` | Square root of `a`. The body has only `a`. |
| POST | `/api/v1/percentage` | `a` percent of `b`, so `20` and `150` give `30` |
| GET | `/healthz` | `{"status":"ok"}` |

```bash
curl -X POST http://localhost:7341/api/v1/divide \
  -H 'Content-Type: application/json' \
  -d '{"a": 10, "b": 4}'
# {"operation":"divide","result":2.5}

curl -X POST http://localhost:7341/api/v1/add \
  -H 'Content-Type: application/json' \
  -d '{"a": 0.1, "b": 0.2}'
# {"operation":"add","result":0.3}

curl -X POST http://localhost:7341/api/v1/sqrt \
  -H 'Content-Type: application/json' \
  -d '{"a": 16}'
# {"operation":"sqrt","result":4}
```

Results are rounded to 15 significant digits, the precision a float64 keeps for any decimal number. That is why `0.1 + 0.2` returns `0.3` and `1 / 3` returns `0.333333333333333`.

### Errors

Every error uses the same body. `code` is stable and meant for programs, `message` is meant for people.

```bash
curl -X POST http://localhost:7341/api/v1/divide \
  -H 'Content-Type: application/json' \
  -d '{"a": 1, "b": 0}'
# {"error":{"code":"division_by_zero","message":"division by zero is not allowed"}}
```

| Status | Code | When |
| --- | --- | --- |
| 400 | `invalid_json` | The body is empty, is not valid JSON, or is not a single JSON object. |
| 400 | `invalid_input` | `a` or `b` is missing, null or not a number, a number is too large to read, the body has an unknown or repeated field, or `b` is sent to `/sqrt`. Field names are case-sensitive. |
| 404 | `not_found` | The route does not exist, such as `/api/v1/modulo`, or the path is not canonical, such as `/api/v1//add`. |
| 405 | `method_not_allowed` | The method is not `POST` on an operation, or not `GET` on `/healthz`. |
| 413 | `request_too_large` | The body is larger than 1 KiB. |
| 415 | `unsupported_media_type` | `Content-Type` is not `application/json`. |
| 422 | `division_by_zero` | `b` is zero on `/divide`, or `a` is zero and `b` is negative on `/power`. |
| 422 | `not_a_real_number` | The square root of a negative number, or a negative base with a fractional exponent on `/power`, such as `(-8)^0.5`. |
| 422 | `result_out_of_range` | The result is too large to represent, as in `1e308 * 10`. |
| 500 | `internal_error` | An unexpected server error. |

## Configuration

The services read these environment variables.

| Variable | Default | Description |
| --- | --- | --- |
| `PORT` | `7341` | Port the API listens on. |
| `API_UPSTREAM` | `http://api:7341` | Address nginx forwards `/api` to, in the web image. |

## Project structure

```
apps/
  api-calculator/    Go API, standard library only
    cmd/api/         entry point
    internal/        calculator rules, HTTP layer and config, each with its tests
    Dockerfile       image of the API service
  web-calculator/    React + TypeScript web app, built with Vite
    nginx/           nginx config used by the web image
    Dockerfile       image of the web app, served by nginx
docs/
  back/              backend decisions
  front/             frontend decisions
  shared/            decisions that affect both apps
scripts/             scripts behind the make commands
AGENTS.md            product requirements and code rules for AI agents
compose.yaml         runs both services together in Docker
```

## Branches

New work is done on `dev`. `main` only receives code through `make production`, which runs every check, builds both Docker images, shows the commits and asks for confirmation before moving `main` to `dev`.

## Design decisions

- The API is a small stateless service. Each operation lives in its own file and has its own route.
- The arithmetic lives in its own Go package with no HTTP code, so the rules are tested with plain function calls.
- A malformed request returns 400, and a well-formed request with no valid result, such as a division by zero, returns 422.
- The API and the web app are separate services with their own images, joined by Docker Compose.
- The browser always talks to one origin. Vite proxies `/api` in development and nginx does it in Docker, so there is no CORS setup.
- The API uses only the Go standard library.
- Every error response has the same JSON format with a stable `code`.
- The web app is a form. The user picks an operation, types the numbers and sees the calculation written out, such as `10 ÷ 4 = 2.5`.
- The web app only checks that each field holds a number. Every mathematical rule and every result comes from the API.
- Changing a number cancels the request in flight, so an old answer never appears for new numbers.
- The web app has a dark design system kept in CSS variables, with every animation behind `prefers-reduced-motion`. The rules are in `AGENTS.md`.

The reasons behind each choice are in [shared](docs/shared/decisions.md), [backend](docs/back/decisions.md) and [frontend](docs/front/decisions.md) decisions.

## Assumptions

- Numbers are JSON numbers read as 64-bit floats, so they go up to about ±1.8e308 and keep 15 significant digits. Results are rounded to 15 digits, a result too small to represent becomes `0`, and `-0` is returned as `0`.
- `percentage` means `a` percent of `b`.
- `0 ^ 0` is `1`, as on most calculators.
- Division by zero is always an error, including `0 / 0` and zero raised to a negative exponent, instead of returning infinity or NaN.
- A negative base with a fractional exponent is rejected as not a real number. This includes `(-8) ^ (1/3)`, whose real cube root is `-2`, because `1/3` has no exact float64 form.
- The square root takes only `a`. Sending `b` is an error instead of being ignored, so a client bug does not go unnoticed.
- The API is stateless and keeps no history of calculations.
- The API sends no CORS headers. Browsers reach it through the same origin as the web app, using the Vite proxy in development and nginx in Docker. Other clients, such as `curl`, call it directly.
