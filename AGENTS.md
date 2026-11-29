# AGENTS.md

Guidance for AI coding agents working in this repository.

## Product requirements

These rules come from the project brief. Every change must keep them true. When a request conflicts with them, or adds scope outside them, point out the conflict before writing any code.

### Operations

- Required: addition, subtraction, multiplication and division.
- Optional: exponentiation, square root and percentage. Start them only after the required operations are done and tested.

### API

- Written in Go.
- Exposes REST endpoints for the calculator operations.
- Validates every input and handles edge cases. These include division by zero, missing or non-numeric values, a wrong number of operands, and results that are not finite numbers.
- Returns results and errors as JSON.

### Web app

- Written in React with TypeScript.
- Gives an intuitive way to enter input and see the result.
- Validates input and shows errors clearly, including errors returned by the API.
- Works on small screens.
- Sends every calculation to the API. The web app never computes a result by itself.

### Quality and deliverables

- Clean, readable and idiomatic code on both sides.
- Unit tests for the key behavior of both layers, with a coverage report.
- A README with setup, how to run each app, API call examples, and the design decisions and assumptions.
- A Dockerfile that runs both apps together.

### Scope

- Correctness, clarity and maintainability come before extra features.
- Out of scope unless explicitly asked: authentication, user accounts, databases or saved history, external services, translations, visual themes.
- Do not switch languages or frameworks. Do not add a dependency without a clear reason, and record that reason in `docs/`.

## Project layout

```
apps/api-calculator/     Go API, standard library only
  cmd/api/               entry point, wires config, router and server
  internal/calculator/   arithmetic rules, no HTTP
  internal/httpapi/      routes, handlers, middleware, server lifecycle
  internal/config/       settings from environment variables
apps/web-calculator/     React + TypeScript, built with Vite
  src/api/               backend client
  src/components/        UI pieces
  src/hooks/             calculator state
  src/lib/               pure helpers such as validation and formatting
  src/test/              test setup
docs/back/               backend decisions
docs/front/              frontend decisions
docs/shared/             decisions that affect both apps
scripts/                 scripts behind the make commands
compose.yaml             runs both services together in Docker
```

Each app has its own `Dockerfile`. The web app also has `nginx/default.conf.template`.

## Commands

Run `make` to list every command.

| Command | What it does |
| --- | --- |
| `make install` | Downloads every dependency. |
| `make dev` | Starts or restarts both apps locally with hot reload. Web on 7340, API on 7341. |
| `make docker` | Rebuilds both images and starts or restarts the services with Docker Compose. Web on 7342, API on 7343. |
| `make kill` | Stops everything started by `make dev` and `make docker`. |
| `make check` | Runs gofmt, go vet, Go tests, oxlint, type checks, web tests and the web build. |
| `make coverage` | Writes the HTML coverage reports of both apps. |
| `make production` | Releases `dev` to `main`. Only a person runs it. |

Per app, when only one side changed:

- API tests and coverage: `cd apps/api-calculator && go test -coverpkg=./internal/... -coverprofile=coverage.out ./internal/... && go tool cover -func=coverage.out`
- Web tests and coverage: `cd apps/web-calculator && npm run coverage`

Run `make check` before calling a change done.

## Ports and routing

The web app runs on 7340 and the API on 7341. Vite proxies `/api` to the API, so the web app always calls relative paths like `/api/v1/...`. In Docker, nginx serves the web app and forwards `/api` to the API service. The API serves only the API and never the web app. Do not add CORS or a variable with the API address to the web app.

## Git workflow

- Features are built on the `dev` branch.
- `main` receives code only through `make production`, which runs every check, asks for confirmation and fast-forwards `main` to `dev`.
- AI agents never commit, push, merge, pull, rebase or cherry-pick, and never run `make production`. Changes stay uncommitted for a person to review.

## Code rules

### General

- Clean, readable code with small functions and clear names.
- Code, identifiers, comments and docs are written in English.
- No emojis anywhere. This covers code, comments, logs, UI text, docs and commit messages.
- Go code has no function literals. TypeScript may use arrow functions. The rules for each language are below.
- Use object orientation where it helps. Things with state or dependencies are classes, or structs with methods in Go. Use interfaces for polymorphism. Use inheritance, or embedding in Go, only when it removes real duplication.

### Comments

- One direct comment above a type or function, explaining its purpose or the reason behind a non-obvious choice.
- No comments inside function bodies. If a block needs one, extract it into a named function instead.
- No comment that repeats the name or the code, and no long explanations. A declaration whose name says everything gets no comment.

### Go

- No function literals. This means no `func(...) {...}` values, no `go func()` and no `defer func()`. Use named functions or methods. Middlewares are structs that implement `http.Handler`.
- For subtests, give the test case type a `run(t *testing.T)` method and call `t.Run(tc.name, tc.run)`.
- Expected failures, such as division by zero, are returned as errors. Never panic for them.
- `internal/calculator` must not import `net/http` or `encoding/json`.
- Each operation is one file in `internal/calculator` with a type that implements `Operation`, listed in `Operations()`. It embeds `binary` or `unary` to declare how many operands it takes. Its route is `/api/v1/<name>`.
- Errors sent to clients use the `{"error": {"code", "message"}}` format. The routes, codes and statuses are documented in `README.md`. Keep the README, the tests and the code in sync.
- Tests sit next to the code they test, as in `add.go` and `add_test.go`, and use the external test package, such as `package calculator_test`, so they see only exported identifiers. `export_test.go` exposes an unexported identifier to tests when one is needed. Every error the API can return needs a test.
- Request bodies are decoded with `encoding/json/v2`, which matches field names exactly and rejects duplicates.
- Tests use only `testing` and `net/http/httptest`. `FuzzArithmeticLaws` and `FuzzOperationRequests` must keep passing when the math or the request handling changes.
- A test must fail when the behavior it names breaks. Do not add a case from the same equivalence class as an existing one, do not derive the expected value with the same code or list the implementation uses, and keep the arithmetic in package calculator instead of repeating it in HTTP tests.

### TypeScript and React

- React components are functions, never classes. Components and exported functions use `function` declarations, such as `export default function Keypad()`. Arrow functions are fine for callbacks, event handlers and small local helpers.
- Logic without UI goes in classes. Examples are `CalculatorOperation`, `CalculatorClient`, `ApiError` and `InputValidator`.
- The web app only checks the format of the numbers. Every mathematical rule and every result comes from the API, and the screen shows the API answer as it comes.
- Components receive a `CalculationService` instead of creating the client, so tests can pass a fake. Only `App` creates `CalculatorClient`.
- `erasableSyntaxOnly` is on. Use union types instead of `enum`, declare class fields explicitly instead of constructor parameter properties, and do not use namespaces.
- Strict mode is on. Avoid `any` and the non-null assertion `!`.
- Test files sit next to the code, as in `Name.test.tsx`. Find elements by role, label or visible text.
- Visual design is out of scope for now. Use only neutral grays and do not add colors or styling work until asked.

## Docs

- `README.md` at the root is the only README. It covers requirements, how to run, tests, API examples and a short summary of the decisions with links to `docs/`.
- When a decision is made, such as a library, an API shape or a trade-off, add or update an entry in `docs/back/decisions.md`, `docs/front/decisions.md` or `docs/shared/decisions.md`.
- An entry has a short title, the idea in plain words, where it shows up in this project, and what it means for the code. When a decision changes, edit its entry instead of adding one that contradicts it.
- Write short sentences with plain words. Do not use em dashes.
