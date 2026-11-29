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
- Follow the design system below for every visual change.

## Design system

The web app has one visual language. Its tokens are CSS variables at the top of `apps/web-calculator/src/index.css`. Use a token instead of a raw value, and add a new token there before using a value the list does not have.

### Colors

| Token | Value | Use |
| --- | --- | --- |
| `--color-night` | `#201733` | Page and navbar background |
| `--color-night-raised` | `#241b3b` | Cards |
| `--color-night-high` | `#2e1c52` | Hover surfaces |
| `--color-plum` | `#382757` | Deep accents |
| `--color-violet` | `#8333d4` | Logo and soft background glows |
| `--color-glint` | `#e79cff` | Glint ring of the primary button |
| `--color-mint` | `#9ff4d9` | The single accent: selected option, primary button, result, focus ring |
| `--color-lavender` | `#f2e6ff` | Text on dark surfaces |
| `--color-lavender-muted` | lavender at 72% | Labels and secondary text |
| `--color-lavender-hint` | lavender at 56% | Hints and small notes, the faintest text allowed |
| `--color-line` | lavender at 14% | Borders and dividers |
| `--color-line-strong` | lavender at 35% | Hover borders and link underlines |
| `--color-night-translucent` | night at 85% | Navbar background over the blur |
| `--color-violet-glow` | violet at 35% | Radial glow behind the content |
| `--color-mint-glow` | mint at 8% | Second radial glow |
| `--color-mint-line` | mint at 40% | Border of mint tags |
| `--color-mint-dimmed` | mint at 60% | Disabled primary button |
| `--color-glint-core` | `#ffffff` | Brightest point of the glint |
| `--color-glint-fade` | glint at 20% | Tail of the glint |
| `--color-danger` | `#ffa3b5` | Errors |
| `--color-danger-soft` | danger at 10% | Error background |
| `--color-danger-line` | danger at 40% | Error border |

- The interface is dark. Text is lavender on night, never pure white on black.
- Mint marks only what matters most on a screen, such as the selected option, the primary action and the result. Use it sparingly.
- Violet appears in the logo and in soft radial glows behind the content, not on text or buttons.
- Errors use the danger color on a tinted background and always come with text, never color alone.
- Text keeps a contrast of at least 4.5:1 with its background, including hints and placeholders. Lavender below 56% opacity on night fails it.
- No raw color values outside `:root`. The only exception is `#000` inside a CSS mask, which reads only opacity and is never visible.

### Typography

- Satoshi, loaded in `index.html` from its official free font service, with weights 400, 500 and 700 and `system-ui` as fallback. Font files are not committed.
- Headings use weight 700, line-height 1.1, letter-spacing -0.02em and a fluid size with `clamp`.
- Body text is 1rem with line-height 1.5. Labels are 0.875rem, weight 500, in muted lavender.
- Inputs use at least 1rem, so phones do not zoom in on focus.

### Shapes and depth

- Buttons, chips and tags are pills (`--radius-pill`). Cards use `--radius-card` and fields use `--radius-field`.
- Cards have a 1px `--color-line` border and `--shadow-card`.
- Focus shows the mint ring `--shadow-focus`. Never remove an outline without that replacement.

### Motion

- Every animation sits inside `@media (prefers-reduced-motion: no-preference)`. With reduced motion the page is static and complete.
- Headings enter with blur-in, from opacity 0 and a 14px blur to clear, over 1s ease-out. Cards rise 16px over 0.8s with `--ease-out-soft`. Each new result replays blur-in over 0.5s.
- Interactions use color and shadow transitions of 150 to 200ms with `--ease-standard`, and pressed elements scale to 0.97.
- The primary button shows a conic-gradient glint ring that spins while it is hovered or focused.
- Animate only opacity, transform, filter and custom properties that only repaint, such as the glint angle. Never animate layout properties such as width, height, margin or top.

### Brand and page head

- The logo is an original mark in `public/logo.svg`, a mint equals sign on a violet tile with a lavender spark. It is the favicon, the manifest icon and the navbar mark.
- Never use logos, wordmarks, illustrations, images or copy from any other brand.
- The footer credits the author, Luis H. Saul, with a link to the portfolio. Keep it on every layout.
- A link that leaves the app opens in a new tab with `target="_blank"` and `rel="noopener noreferrer"`, shows the external link icon, and has an `aria-label` that starts with the visible text and ends with "(opens in a new tab)".
- `index.html` keeps this head structure: title of up to 60 characters, description of 70 to 160 characters, author, theme-color, color-scheme, `format-detection` with `telephone=no`, `apple-mobile-web-app-title`, the SVG icon, the apple touch icon, the manifest, Open Graph tags (type, locale, site name, title, description), Twitter card tags and `WebApplication` JSON-LD with the author. The body starts with a `noscript` message.
- The PNG icons in `public/` are rendered from `logo.svg`. The apple touch icon and the maskable icon use a square tile without rounded corners, because the system rounds or crops them, and the maskable icon scales the mark to 80% so it stays inside the safe circle.
- `public/robots.txt` allows the app and disallows `/api/`. Add `canonical`, `og:url`, `og:image`, `twitter:image` and a sitemap once the app has a public address, since they need absolute URLs.

## Docs

- `README.md` at the root is the only README. It covers requirements, how to run, tests, API examples and a short summary of the decisions with links to `docs/`.
- When a decision is made, such as a library, an API shape or a trade-off, add or update an entry in `docs/back/decisions.md`, `docs/front/decisions.md` or `docs/shared/decisions.md`.
- An entry has a short title, the idea in plain words, where it shows up in this project, and what it means for the code. When a decision changes, edit its entry instead of adding one that contradicts it.
- Write short sentences with plain words. Do not use em dashes.
