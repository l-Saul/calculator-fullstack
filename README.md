# Calculator

A full-stack calculator. A Go REST API does the math and a React + TypeScript web app sends every calculation to it. It supports addition, subtraction, multiplication, division, exponentiation, square root and percentage.

![The calculator showing 5377.13 × 100 = 537713 on a seven-segment display](docs/screenshot.png)

## Setup

You need Go 1.27+, Node.js 22.12+ and a macOS or Linux terminal (on Windows, use WSL). After cloning, two commands start everything.

**1. Clone the repository**

```bash
git clone https://github.com/l-Saul/calculator-fullstack.git
cd calculator-fullstack
```

**2. Install the dependencies**

```bash
make install
```

It checks Go, Node.js and the other tools it needs, says what is missing, and downloads the dependencies of both apps.

**3. Start the app**

```bash
make dev
```

It starts the API and the web app and prints the links when both are ready.

**4. Open http://localhost:7340**

Press Ctrl+C to stop. Running `make dev` again restarts both apps.

## Running the frontend and backend

`make dev` runs both with hot reload.

| | URL |
| --- | --- |
| Web app | http://localhost:7340 |
| API | http://localhost:7341 |

Ports can be changed with `make dev WEB_PORT=9000 API_PORT=9001`, and `make kill` stops anything left running.

Each app on its own:

```bash
cd apps/api-calculator && go run ./cmd/api    # API on port 7341
cd apps/web-calculator && npm run dev         # web app on port 7340, forwards /api to port 7341
```

With Docker, which must be installed and running:

```bash
make docker    # or: docker compose up --build
```

The web app runs on http://localhost:7342, served by nginx, which forwards `/api` to the API. The API is also published on http://localhost:7343. Each app has its own Dockerfile.

Run `make` to list every command.

## API

Every operation is `POST /api/v1/{operation}` with `Content-Type: application/json` and the body `{"a": number, "b": number}`. The square root takes only `a`. The answer is `{"operation": string, "result": number}`.

| Route | Result |
| --- | --- |
| `/api/v1/add` | `a + b` |
| `/api/v1/subtract` | `a - b` |
| `/api/v1/multiply` | `a * b` |
| `/api/v1/divide` | `a / b` |
| `/api/v1/power` | `a` to the power `b` |
| `/api/v1/sqrt` | square root of `a` |
| `/api/v1/percentage` | `a` percent of `b` |

`GET /healthz` returns `{"status":"ok"}`.

```bash
curl -X POST http://localhost:7341/api/v1/divide \
  -H 'Content-Type: application/json' -d '{"a": 10, "b": 4}'
# {"operation":"divide","result":2.5}

curl -X POST http://localhost:7341/api/v1/add \
  -H 'Content-Type: application/json' -d '{"a": 0.1, "b": 0.2}'
# {"operation":"add","result":0.3}

curl -X POST http://localhost:7341/api/v1/sqrt \
  -H 'Content-Type: application/json' -d '{"a": 16}'
# {"operation":"sqrt","result":4}

curl -X POST http://localhost:7341/api/v1/divide \
  -H 'Content-Type: application/json' -d '{"a": 1, "b": 0}'
# {"error":{"code":"division_by_zero","message":"division by zero is not allowed"}}
```

Errors always use `{"error": {"code", "message"}}`. `code` is stable for programs and `message` is for people.

| Status | Code | When |
| --- | --- | --- |
| 400 | `invalid_json` | The body is empty, is not valid JSON, or is not a single JSON object. |
| 400 | `invalid_input` | `a` or `b` is missing, null, not a number or out of range, a field is unknown or repeated, or `b` is sent to `/sqrt`. Field names are case-sensitive. |
| 404 | `not_found` | The route does not exist or the path is not canonical, such as `/api/v1//add`. |
| 405 | `method_not_allowed` | The method is not `POST` on an operation, or not `GET` on `/healthz`. |
| 413 | `request_too_large` | The body is larger than 1 KiB. |
| 415 | `unsupported_media_type` | `Content-Type` is not `application/json`. |
| 422 | `division_by_zero` | `b` is zero on `/divide`, or `a` is zero and `b` is negative on `/power`. |
| 422 | `not_a_real_number` | Square root of a negative number, or a negative base with a fractional exponent. |
| 422 | `result_out_of_range` | The result is too large to represent, as in `1e308 * 10`. |
| 500 | `internal_error` | Unexpected server error. |

## Tests and coverage

```bash
make check       # formatting, lint, type checks, tests and builds of both apps
make coverage    # HTML reports in apps/api-calculator/coverage.html and apps/web-calculator/coverage/index.html
```

| Layer | Statement coverage |
| --- | --- |
| API (Go) | 98.8% |
| Web app (React) | 99.3% |

The API tests check each operation, laws of arithmetic such as `a + b = b + a` and `(a / b) * b = a` on hundreds of number pairs, every error the API returns, generated request bodies and graceful shutdown. The web tests check input validation, what a field accepts while the user types, the API client, and the screen with a fake API, including errors, the loading state and answers that arrive after the numbers changed. Both suites were also checked with mutation testing. Python scripts injected realistic bugs one at a time, such as a swapped operand or a removed zero check, and the tests caught every one.

## Design decisions

- The API is a stateless service that uses only the Go standard library. The arithmetic lives in its own package with no HTTP code, one file per operation.
- Results are rounded to 15 significant digits, the precision a float64 keeps, so `0.1 + 0.2` returns `0.3`.
- A malformed request returns 400 and a valid request with no result, such as a division by zero, returns 422.
- The web app never calculates. It only checks that each field holds a number and shows what the API answers.
- The browser always talks to one origin, through the Vite proxy in development and nginx in Docker, so there is no CORS setup.
- The API and the web app are separate services with their own images, joined by Docker Compose.

The reasons behind these and other choices are in [docs/back.md](docs/back.md), [docs/front.md](docs/front.md) and [docs/shared.md](docs/shared.md).

## Assumptions

- Numbers are 64-bit floats, so they go up to about ±1.8e308 with 15 significant digits. A result too small to represent becomes `0`, and `-0` is returned as `0`.
- Numbers are typed with a decimal point. A comma typed in a field becomes a point, and letters are not accepted.
- `percentage` means `a` percent of `b`, so `20` and `150` give `30`.
- `0 ^ 0` is `1`, as on most calculators.
- Division by zero is always an error, including `0 / 0` and zero raised to a negative exponent.
- A negative base with a fractional exponent is not a real number. This includes `(-8) ^ (1/3)`, because `1/3` has no exact float64 form.
- Sending `b` to the square root is an error, so a client bug does not go unnoticed.
- The API keeps no history and sends no CORS headers.

## Future improvements

- **Expressions.** Accept a full expression such as `1 × 2 + 3 / 2` and return `3.5`, following operator precedence and parentheses. This needs an expression endpoint with a parser in the API and digit keys on the calculator.
- **Localized numbers.** Read and show numbers in the format of the user's region, such as `1.234,5` in Brazil and `1,234.5` in the United States, with the browser's `Intl.NumberFormat`. The API keeps standard JSON numbers, so only the web app changes.
- **Financial functions**, like those of financial calculators: time value of money, net present value, internal rate of return and amortization schedules.
- **Scientific functions:** trigonometry, logarithms, factorials and constants such as π and e.

## How I worked with AI

I built this project with Claude Code as a pair programmer, to move faster. The AI wrote most of the code, and the engineering was mine. I designed the architecture, set the coding and testing rules, researched what I needed, made every trade-off and reviewed every change.

I worked in short loops. I gave the goal and the constraints, the AI wrote the code, and I checked the result against the assignment, usually adding a verification step. That is where the property tests for the laws of arithmetic, the mutation testing and the end-to-end check in a real browser came from. The AI never committed, and every commit was mine.

## Project structure

```
apps/api-calculator/    Go API: cmd/api, internal/calculator, internal/httpapi, internal/config
apps/web-calculator/    React + TypeScript web app, nginx config and Dockerfile
docs/                   design decisions: back.md, front.md, shared.md
scripts/                scripts behind the make commands
compose.yaml            runs both services together
AGENTS.md               product requirements and code rules for AI agents
```
