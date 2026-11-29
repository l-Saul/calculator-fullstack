# Calculator Full Stack

A calculator with a Go REST API and a React + TypeScript web app. The web app sends each operation to the API, which validates the input and returns the result as JSON.

Status: the project structure, tooling and tests are in place. The calculator endpoints and the UI are being built.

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
| `make docker` | Rebuilds the image and starts or restarts the full app in Docker on http://localhost:7342. |
| `make check` | Runs formatting, lint, type checks, tests and builds of both apps. |
| `make production` | Releases the `dev` branch to `main` after every check and a confirmation. |

Ports can be changed per run, as in `make dev WEB_PORT=9000 API_PORT=9001` or `make docker DOCKER_PORT=9002`.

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

`make docker` builds the image and runs it on http://localhost:7342. Without make, the same is done with these commands.

```bash
docker build -t calculator-fullstack .
docker run --rm -p 7342:7341 calculator-fullstack
```

Inside the image, the Go server answers the API and also serves the built web app.

## Tests and coverage

`make check` runs every test of both apps. Coverage reports are generated per app.

```bash
cd apps/api-calculator
go test -coverprofile=coverage.out ./... && go tool cover -func=coverage.out
go tool cover -html=coverage.out -o coverage.html
```

```bash
cd apps/web-calculator
npm run coverage   # summary in the terminal, full report in coverage/index.html
```

## API

Every error uses the same body, so clients read errors in one way.

```json
{ "error": { "code": "not_found", "message": "route not found" } }
```

| Method | Path | Description |
| --- | --- | --- |
| GET | `/healthz` | Health check. Returns `{"status":"ok"}`. |

```bash
curl http://localhost:7341/healthz
# {"status":"ok"}
```

The calculator endpoints will be listed here as they are added.

## Configuration

The API reads two environment variables.

| Variable | Default | Description |
| --- | --- | --- |
| `PORT` | `7341` | Port the API listens on. |
| `STATIC_DIR` | empty | Folder with the built web app. When set, the API also serves it. The Docker image sets it to `/app/web`. |

## Project structure

```
apps/
  api-calculator/    Go API, standard library only
  web-calculator/    React + TypeScript web app, built with Vite
docs/
  back/              backend decisions
  front/             frontend decisions
  shared/            decisions that affect both apps
scripts/             scripts behind the make commands
AGENTS.md            product requirements and code rules for AI agents
Dockerfile           single image with the API and the web app
```

## Branches

New work is done on `dev`. `main` only receives code through `make production`, which runs every check and the Docker build, shows the commits and asks for confirmation before moving `main` to `dev`.

## Design decisions

- The arithmetic lives in its own Go package with no HTTP code, so the rules are tested with plain function calls.
- The browser always talks to one origin. Vite proxies `/api` in development and the Go server serves the web app in Docker, so there is no CORS setup.
- The API uses only the Go standard library.
- Every error response has the same JSON format with a stable `code`.

The reasons behind each choice are in [shared](docs/shared/decisions.md), [backend](docs/back/decisions.md) and [frontend](docs/front/decisions.md) decisions.
