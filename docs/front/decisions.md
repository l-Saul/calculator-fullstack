# Frontend decisions

The web app lives in `apps/web-calculator`. Decisions that affect both apps are in [shared decisions](../shared/decisions.md).

### Vite, React and TypeScript

Vite runs the dev server with the `/api` proxy and builds the static files that nginx serves in Docker. TypeScript runs in strict mode, so a missing field in an API response or a value that can be null is caught when compiling and not in the browser.

### Object orientation where it helps

React components are plain function declarations. Class components are a legacy API in React and cannot use hooks. Classes go in the parts without UI. The API client will be a class that knows the base path and the error format, and API errors will be classes that extend `Error`, so code can check `error instanceof ApiError` and read its `code`. Components only render and forward events, and the logic behind them can be tested without rendering anything.

### Function style

Components and exported functions are `function` declarations, as in the React docs, so they look the same in every file and appear by name in stack traces. Arrow functions are used for callbacks, event handlers and small local helpers, where they are shorter and stay next to the code that uses them.

### Only TypeScript syntax that can be erased

`erasableSyntaxOnly` is on, which allows only TypeScript that disappears when types are removed. Classes declare their fields explicitly instead of using constructor parameter properties, and a fixed set of values is a union type such as `'add' | 'subtract'` instead of an `enum`. The compiled JavaScript matches the source line by line, which keeps debugging simple.

### nginx serves the web app in Docker

The web app has its own Dockerfile. It builds the static files with Node and serves them with nginx, which also forwards `/api` to the API service. The address of the API comes from the `API_UPSTREAM` variable, so the same image works with any API location. The runtime image runs nginx as a non-root user.

### Folders by responsibility

`src/api` talks to the backend, `src/components` holds the UI pieces, `src/hooks` keeps the calculator state, `src/lib` has pure helpers such as input validation, and `src/test` has the test setup. Each folder answers one question, so a new file has an obvious place.

### Tests close to the code

Each test file sits next to the file it tests, as in `App.test.tsx`. Tests use Vitest with Testing Library and find elements by role and visible text, the way a user does. A test then breaks when behavior changes and not when the markup is reorganized.

### Neutral look for now

The UI uses plain grays from `index.css` until layout and colors are designed. Styling stays out of the components for now, so it can change later without touching logic.
