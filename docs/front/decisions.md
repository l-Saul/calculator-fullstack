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

### Contrast measured, not guessed

The contrast of every text color on its background was computed with the WCAG formula. Two failed the 4.5:1 minimum, the footer note at 4.49:1 and the result hint at 3.35:1, both lavender at low opacity on the night background. They now share the `--color-lavender-hint` token at 56% opacity, which gives 5.30:1, and `AGENTS.md` records that nothing fainter is allowed. Raw colors outside `:root` were also moved into tokens, so a future change to the palette happens in one place.

### Checked end to end in a real browser

The unit tests use a fake service, so the full path was also checked by driving the real page in headless Chrome against the real Go API, through the Vite proxy. All seven operations, the four calculation errors, invalid input that sends no request, the single field of the square root, a phone viewport without horizontal overflow and an API that is down all behaved as expected, with no JavaScript errors in the console. The first run seemed to hang on the eighth request, but the cause was the test script, which did not read the terminal output and blocked the API's log writes. With the output read, 40 requests in a row passed.

### A dark design system in CSS variables

Every color, radius, shadow, easing curve and duration is a CSS variable at the top of `index.css`, and the rules for using them are in `AGENTS.md`. The interface is dark, with lavender text on a deep night background, soft violet glows behind the content and mint as the single accent for the selected option, the primary button, the result and the focus ring. Components only carry class names, so a later change to the look touches one file and no logic.

### Satoshi from its official font service

The font is Satoshi, free for commercial use and loaded from its official service in `index.html`, with `system-ui` as fallback. The font files are not part of the repository, which respects the font license. Text stays readable with the fallback while the font loads or when the service cannot be reached.

### Motion that respects the user

Headings fade in from a blur, the card rises into place, each new result replays a short blur-in, and the primary button shows a spinning glint ring on hover or focus. All of it sits inside `prefers-reduced-motion: no-preference`, so a user who asks for less motion gets a static, complete page. Only opacity, transform and filter are animated, which keeps the browser from recalculating the layout on every frame.

### An original logo and a complete page head

The logo is an original mark, a mint equals sign on a violet tile, used as the favicon, the manifest icon and the navbar mark. `index.html` carries the title, description, author, theme color, color scheme, manifest, Open Graph and Twitter card tags, so the page has a proper title and preview when it is shared or installed. `og:image`, `og:url` and `canonical` need a public address and are left out until the app has one.

### Metadata for phones, installs and search

Safari on iPhone turns long digit sequences into phone links, which on a calculator would make a result like `12345678901` dial a number when tapped, so `format-detection` turns that off. The iPhone ignores SVG icons on the home screen, so a 180 pixel PNG apple touch icon sits next to the SVG favicon. The manifest lists PNG icons of 192 and 512 pixels for installs on Android, plus a maskable icon whose mark is scaled to 80%, because a check showed the spark of the full-size mark falls outside the safe circle that Android crops to. `WebApplication` JSON-LD tells search engines what the page is and who made it, a `noscript` message explains the blank page when JavaScript is off, and `robots.txt` keeps crawlers away from `/api/`, whose routes only accept POST. The nginx MIME list has no entry for `.webmanifest`, so a dedicated location serves it as `application/manifest+json`.

### External links say they open a new tab

The footer credits the author with a link to the portfolio, which opens in a new tab. `rel="noopener noreferrer"` keeps the opened page from controlling the calculator tab. An icon shows the new tab to sighted users, and the `aria-label` "Luis H. Saul (opens in a new tab)" tells screen reader users the same thing. The label starts with the visible name, so voice control users can still activate the link by saying what they see.

### Checked on real screen sizes

The layout was checked in a headless browser at 1280, 390 and 320 pixels wide, with and without reduced motion. The operation chips wrap from three columns to one, the two fields stack on narrow screens, and nothing overflows horizontally.
