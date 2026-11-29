# Frontend decisions

The web app lives in `apps/web-calculator`. Decisions that affect both apps are in [shared decisions](../shared/decisions.md).

### Vite, React and TypeScript

Vite runs the dev server with the `/api` proxy and builds the static files that nginx serves in Docker. TypeScript runs in strict mode, so a missing field in an API response or a value that can be null is caught when compiling and not in the browser.

### A form instead of a keypad

The user picks an operation, types one or two numbers and sees the calculation written out, such as `10 ÷ 4 = 2.5`. Each operation sends one request with its own operands, which maps directly to the API. A keypad would need the web app to read chained expressions such as `2 + 3 × 4`, which means parsing and operator precedence on the client. The labels change with the operation, such as Base and Exponent for the power, so the user knows what each field means.

### The web app never calculates

`InputValidator` only checks that each field holds a number the API can read. Rules such as division by zero, a negative square root or a result out of range belong to the API, and the screen shows the API's answer as it comes. A test gives the screen a fake service that answers 42 to `2 + 2`, and the screen must show 42. The math then has one source of truth, and a change in a rule never needs two releases.

### Object orientation where it helps

React components are function declarations, because class components are a legacy API in React and cannot use hooks. Classes hold the parts without UI. `CalculatorOperation` knows the name, symbol and field labels of an operation and how to write a finished calculation. `PrefixOperation` and `PercentageOperation` extend it and override only how they are written, as in `√16` and `20% of 150`. `CalculatorClient` talks to the API, `ApiError` extends `Error` with the error `code` and HTTP `status`, and `InputValidator` checks the fields.

### Components depend on an interface

`Calculator` receives a `CalculationService`, the interface that `CalculatorClient` implements. Tests pass a fake service and control exactly when and how it answers, so they can check the loading state, a late answer or an API error without a server. Only `App` creates the real client.

### Old answers never reach the screen

Every change to the operation or to a field cancels the request in flight with an `AbortController` and clears the last answer. A slow answer for `1 + 2` cannot appear after the user already changed the numbers. The client lets a cancelled request end as a cancellation instead of a network error, so the screen does not report a failure the user caused on purpose.

### Errors are shown by code

The screen chooses its text from the error `code`, never from the HTTP status or the message. Known codes such as `division_by_zero` get a short sentence. Other API errors keep the API message, which already names the field to fix. A failed connection becomes `network_error`, and an answer that is not the expected JSON, such as the HTML page nginx sends when the API is down, becomes `unexpected_response`. Both are shown as the service being unavailable.

### Text inputs instead of number inputs

The fields are `type="text"`. A `type="number"` input reports an empty value for partial text such as `1e`, so the validator could not explain what is wrong. The default keyboard is kept on phones, because the decimal keypad of some phones has no minus sign. The font size of 1rem keeps phones from zooming in on focus.

### Accessible by default

The operations are radio buttons inside a fieldset, so they work with the keyboard and screen readers. Each field error is linked to its input with `aria-describedby` and marks the input with `aria-invalid`. The result sits in an `output` element, which screen readers announce when it changes, and errors use `role="alert"`. Tests find elements by these roles and labels, so a change that breaks them breaks a test.

### Only TypeScript syntax that can be erased

`erasableSyntaxOnly` is on, which allows only TypeScript that disappears when types are removed. Classes declare their fields explicitly instead of using constructor parameter properties, and a fixed set of values is a union type such as `'add' | 'subtract'` instead of an `enum`. The compiled JavaScript matches the source line by line, which keeps debugging simple.

### Function style

Components and exported functions are `function` declarations, as in the React docs, so they look the same in every file and appear by name in stack traces. Arrow functions are used for callbacks, event handlers and small local helpers, where they are shorter and stay next to the code that uses them.

### nginx serves the web app in Docker

The web app has its own Dockerfile. It builds the static files with Node and serves them with nginx, which also forwards `/api` to the API service. The address of the API comes from the `API_UPSTREAM` variable, so the same image works with any API location. The runtime image runs nginx as a non-root user.

### Folders by responsibility

`src/api` talks to the backend, `src/components` holds the UI pieces, `src/hooks` keeps the calculator state, `src/lib` has the classes and helpers without UI, and `src/test` has the test setup and helpers. Each folder answers one question, so a new file has an obvious place.

### Tests close to the code

Each test file sits next to the file it tests, as in `Calculator.test.tsx`. Tests use Vitest with Testing Library and find elements by role and label, the way a user does, so they break when behavior changes and not when the markup is reorganized. The suite was checked by injecting 30 realistic bugs, such as a cancelled request still updating the screen, an error not linked to its field or a submit that reloads the page, and all 30 are caught.

### Neutral look for now

The UI uses plain grays from `index.css` until layout and colors are designed. Styling stays out of the components, so it can change later without touching logic.
