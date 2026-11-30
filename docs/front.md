# Frontend decisions

The web app lives in `apps/web-calculator`. Decisions shared with the API are in [shared.md](shared.md).

### Calculator keys, typed numbers

The card looks like a calculator, with a display, a key for each operation and an equals key, but the numbers are typed in two fields. The user types one or two numbers, picks an operation and sees the calculation on the display, such as `10 ÷ 4 = 2.5`. Each operation maps to one API call, and the field labels change with it, such as Base and Exponent for the power. Digit keys need chained expressions with operator precedence, which is listed as a future improvement.

### The web app never calculates

`InputValidator` only checks that each field holds a number the API can read. Division by zero, negative square roots and out-of-range results are decided by the API, and the screen shows its answer as it comes. A test feeds the screen a fake service that answers 42 to `2 + 2` and requires 42 on screen.

### Classes for logic, functions for components

React components are function declarations, the current React model. Logic without UI lives in classes. `CalculatorOperation` knows the labels of an operation and how to write it, and `PrefixOperation` and `PercentageOperation` override only that, as in `√16` and `20% of 150`. `CalculatorClient` talks to the API, `ApiError` extends `Error` with `code` and `status`, and `InputValidator` checks the fields.

### Components depend on an interface

`Calculator` receives a `CalculationService`, which `CalculatorClient` implements. Tests pass a fake and control when and how it answers, so the loading state, late answers and errors are tested without a server. Only `App` creates the real client.

### Old answers never reach the screen

Changing the operation or a field cancels the request in flight with an `AbortController` and clears the last answer, so a slow answer never appears next to numbers it does not belong to. A cancelled request is not reported as a network error.

### Errors chosen by code

The screen picks its text from the error `code`, never from the HTTP status. Known codes get a short sentence, and other API errors keep the API message, which names the field to fix. A failed connection or a reply that is not the expected JSON, such as the HTML page nginx returns when the API is down, is shown as the service being unavailable.

### Accessible by default

The operation keys are radio buttons, field errors are linked with `aria-describedby` and `aria-invalid`, the result is an `output` live region and errors use `role="alert"`. Inputs are text fields, since `type="number"` hides partial values such as `1e` from the validator.

### Fields that only take numbers

A field only keeps text that can still become a number: digits, one sign at the start, one decimal point and an exponent after a digit, as in `1e-5`. Letters and other symbols never appear, so the only message left is for an unfinished number such as `1e`. A comma becomes a point as it is typed, because the number pad of comma locales, such as Brazilian Portuguese, has no point key, and the user sees the point before calculating. `inputmode="decimal"` opens the number pad on phones. The iPhone number pad has no minus key, so each field has a ± key, kept out of the tab order since keyboards have a minus key.

### Design system in CSS variables

Colors, radii, shadows, easing curves and durations are CSS variables in `index.css`, with the usage rules in `AGENTS.md`. The look is dark, with mint on the controls and orange only on the result, the complement of the purple background, so the answer is the first thing the eye finds. Every text color was measured against its background and reaches the WCAG minimum of 4.5:1. Animations only use opacity, transform, filter and repaint-only properties, and all of them sit behind `prefers-reduced-motion`. The font, Satoshi, loads from its official free service with a system fallback. The result on the display uses DSEG7 Classic, a free seven-segment font of 5 KB kept in `src/assets/fonts` with its SIL Open Font License, and it shrinks with its length so a 15-digit result stays on one line.

### Page head and icons

The logo is an original SVG mark used as favicon, manifest icon and navbar mark, with PNG versions for iOS and Android installs. The head has the title, description, theme color, Open Graph and Twitter tags, `WebApplication` JSON-LD and `format-detection`, which stops iOS from turning long results into phone links. `og:image`, `og:url` and `canonical` need a public address and are left for the deploy.

### Tests

Tests sit next to their files and find elements by role and label, the way a user does. The full path was also checked in headless Chrome against the real API, covering all operations, every calculation error, invalid input, a phone viewport and an API that is down. A Python mutation script injected 32 realistic bugs one at a time, and all were caught by the tests or by the types.
