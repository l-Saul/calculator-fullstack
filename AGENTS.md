# AGENTS.md

Instructions for AI coding agents working in this repository.

## Product requirements

Every change keeps these true. If a request conflicts with them or adds scope outside them, say so before writing code.

- Operations: addition, subtraction, multiplication and division, plus the optional exponentiation, square root and percentage.
- API in Go: REST endpoints for the operations, validation of every input and edge case (division by zero, invalid data), results and errors in JSON.
- Web app in React with TypeScript: intuitive input and result, input validation and clear errors, works on phones. Every calculation goes to the API, and the web app never computes a result itself.
- Quality: clean, idiomatic code, unit tests with a coverage report for both layers, a README with setup, run instructions, API examples, design decisions and assumptions, and a Docker setup that runs both apps.
- Scope: correctness and clarity come before extra features. No authentication, accounts, databases, saved history or translations unless asked. No new dependency without a reason recorded in `docs/`.

## Layout

```
apps/api-calculator/      Go API, standard library only
  cmd/api/                entry point
  internal/calculator/    arithmetic, one file per operation, no HTTP
  internal/httpapi/       routes, handlers, middleware, server
  internal/config/        settings from environment variables
apps/web-calculator/      React + TypeScript, built with Vite
  src/api/                API client and error type
  src/components/         UI components
  src/hooks/              calculator state
  src/lib/                operations, number input, validation, error messages
docs/                     back.md, front.md and shared.md with the decisions
scripts/                  scripts behind the make commands
compose.yaml              runs both services in Docker
```

## Commands

| Command | What it does |
| --- | --- |
| `make install` | Checks the required tools and downloads every dependency. |
| `make dev` | Starts both apps with hot reload. Web on 7340, API on 7341. |
| `make docker` | Builds both images and runs them. Web on 7342, API on 7343. |
| `make kill` | Stops everything the commands above started. |
| `make check` | Runs formatting, lint, type checks, tests and builds of both apps. |
| `make coverage` | Writes the HTML coverage reports of both apps. |

Run `make check` before calling a change done. The web app always calls relative `/api/...` paths. Vite proxies them in development and nginx in Docker, so do not add CORS or an API address variable.

## Code rules

### General

- Clean code with small functions and clear names, written in English, with no emojis anywhere.
- Things with state or dependencies are classes, or structs with methods in Go. Use inheritance, or embedding in Go, only when it removes real duplication.
- At most one comment per type or function, above it, explaining its purpose or a non-obvious choice. No comments inside function bodies and none that repeat the code.

### Go

- No anonymous functions. Use named functions and methods, and write middlewares as types that implement `http.Handler`.
- `internal/calculator` never imports `net/http` or `encoding/json`. Expected failures, such as division by zero, are returned as errors.
- A new operation is one file with a type that implements `Operation`, embeds `binary` or `unary`, and is added to `Operations()`.
- Request bodies are decoded with `encoding/json/v2`. Errors use the `{"error": {"code", "message"}}` format documented in the README.

### TypeScript and React

- Components are function declarations. Arrow functions are fine for callbacks and handlers.
- Logic without UI goes in classes, such as `CalculatorOperation`, `CalculatorClient`, `ApiError` and `InputValidator`.
- The web app only checks the format of the numbers. Every mathematical rule and result comes from the API.
- Number fields go through `acceptEdit` in `src/lib/numberText.ts`, so they only hold text that can become a number, and use `inputmode="decimal"` for the phone number pad.
- Components receive a `CalculationService`. Only `App` creates the real client.
- Strict mode and `erasableSyntaxOnly` are on, so no `any`, no non-null `!`, no `enum` and no parameter properties.

### Tests

- Tests sit next to the code. Go tests use external test packages and only `testing` and `net/http/httptest`. Web tests find elements by role and label.
- A test must fail when the behavior it names breaks. Do not repeat a case of the same kind, do not compute the expected value the way the code does, and keep the arithmetic tests in `internal/calculator`.
- Every error the API can return has a test. `FuzzArithmeticLaws` and `FuzzOperationRequests` must keep passing.

## Design system

Tokens are CSS variables at the top of `apps/web-calculator/src/index.css`. Use a token instead of a raw value, and add a token before using a new value.

| Token | Value | Use |
| --- | --- | --- |
| `--color-night` | `#201733` | Page and navbar background |
| `--color-night-raised` | `#241b3b` | Cards |
| `--color-night-high` | `#2e1c52` | Calculator keys |
| `--color-violet` | `#8333d4` | Logo and background glows |
| `--color-mint` | `#9ff4d9` | Accent of the controls: selected key, equals key, focus ring |
| `--color-ember` | `#fd9c2a` | Result on the calculator display, nowhere else |
| `--color-lavender` | `#f2e6ff` | Text |
| `--color-glint` | `#e79cff` | Glint ring of the equals key |
| `--color-danger` | `#ffa3b5` | Errors |
| `--color-display` | `#160f26` | Calculator display and number fields |

Other tokens are transparent variants of these, such as `--color-lavender-muted` for labels, `--color-lavender-hint` for hints and `--color-line` for borders.

- Dark interface with lavender text. Mint marks the controls and ember orange marks only the result, so the eye goes to the answer first. Errors always come with text, never color alone.
- Text reaches a contrast of at least 4.5:1, including hints. Lavender below 56% opacity on night fails it.
- Satoshi from its official free font service, weights 400, 500 and 700. Headings use weight 700, line-height 1.1 and letter-spacing -0.02em. Inputs use at least 1rem, with right-aligned tabular digits. The result on the display uses the seven-segment font DSEG7 Classic from `src/assets/fonts`, sized by its length so it stays on one line, and its license file stays next to it.
- The calculator card uses `--radius-card` with `--shadow-card`. The display and number fields are sunken, with `--shadow-inset` on `--color-display`. Keys use `--radius-key` with `--shadow-key` and move down when pressed. The header badge is a pill, and focus shows the mint ring `--shadow-focus`.
- Every animation sits behind `prefers-reduced-motion: no-preference` and animates only opacity, transform, filter or repaint-only properties.
- The logo in `public/logo.svg` is original. Never use logos, images or copy from another brand.
- Links that leave the app open in a new tab with `rel="noopener noreferrer"`, an external link icon and an `aria-label` ending in "(opens in a new tab)".
- `index.html` keeps the title, description, theme color, icons, manifest, Open Graph, Twitter and JSON-LD tags. Add `canonical`, `og:url` and `og:image` once the app has a public address.

## Docs

`README.md` at the root is the only README. Record each decision in `docs/back.md`, `docs/front.md` or `docs/shared.md` as a short entry with what was decided and why, and edit the entry when the decision changes.
