# Product Requirements Document: Calculator

| | |
|---|---|
| Document status | All three modes implemented and integrated; automated verification passed; acceptance pending |
| Date | 2026-12-17 |
| Related documents | [README.md](README.md), [ARCHITECTURE.md](ARCHITECTURE.md) |

This document defines what the product must do and how it is judged. The
[architecture document](ARCHITECTURE.md) defines how it is built. When the two
disagree, this document wins for behaviour and the architecture document wins
for structure, and the disagreement is a defect to fix in the same change.

Requirement priorities use MoSCoW: **Must** (blocks acceptance), **Should**
(expected, can be deferred only with a documented reason), **Could** (nice to
have, first to be cut).

Delivery is split into three milestones, in this order:

| Milestone | Content | Status |
|---|---|---|
| **M1** | Shared application foundation and **Scientific mode** | Implemented and verified |
| **M2** | **Simple mode** | Implemented; combined automated verification passed |
| **M3** | **Currency mode** and final integration | Implemented; combined automated verification passed |

Every requirement below carries its milestone. Statements in this document
describe the finished product; the implementation status tables in the README
and in [ARCHITECTURE.md](ARCHITECTURE.md#12-implementation-status) say what
exists at any point in the history.

## 1. Purpose and context

The product is a full-stack calculator delivered as a technical assessment for
Sezzle. A React frontend consumes a Go REST service to perform arithmetic.
Correctness, clarity and maintainability take priority over feature count.

Beyond the assessment baseline (basic and optional operations), the product has
three integrated modes:

1. **Scientific**: compound expressions, parentheses, precedence, logarithms
   with any valid base, and trigonometry.
2. **Simple**: a conventional everyday calculator.
3. **Currency**: currency conversion using real exchange-rate data from an
   external service.

### 1.1 Audience

| Audience | Needs |
|---|---|
| Assessment reviewers | A repository that is easy to run, read and judge: clear setup, clean code, meaningful tests, a coverage report, documented design decisions. |
| End users of the app | Fast, trustworthy calculations with clear feedback and a usable layout on both desktop and phone. |

## 2. Objectives and success measures

| # | Objective | Measure of success |
|---|---|---|
| O1 | Meet every Sezzle requirement | Every row of the traceability matrix in section 9.3 is verified. |
| O2 | Correct, trustworthy results | The reference cases in section 8 and the test suites pass, including `0.1 + 0.2 = 0.3` and `1 ÷ 3 × 3 = 1` in every mode that can express them. |
| O3 | Maintainable code | Layered backend and frontend, enforced module boundaries, linters and formatters clean, no dead code, public behaviour covered by tests. |
| O4 | Verifiable quality | Backend and frontend coverage reports generated from real test runs. Targets are in section 7. |
| O5 | Low-friction review | A reviewer can run the full app with one documented command sequence, or with Docker. |
| O6 | Usable everywhere | The UI works from 320 px wide phones to desktop, with keyboard and screen-reader support in every mode. |
| O7 | Independent modules | Each mode can be built, tested and reviewed on its own against shared interfaces. |

## 3. Scope

### 3.1 In scope

- Three modes in one single-page application with an intuitive mode switcher.
- Go REST API for expression evaluation, operations, currency list and
  currency conversion, with JSON in and out.
- A numeric model that keeps full internal precision separate from display
  precision (section 5.2).
- Input validation, edge-case handling and a uniform error format.
- Server-side caching of exchange rates with stale fallback.
- Unit tests for both layers and coverage reports.
- Continuous integration for combined verification on Linux and Windows, with
  downloadable coverage and verification evidence.
- Documentation (README, architecture, this PRD) kept in sync with the code.
- Docker deployment as a single container (desirable, optional for the
  assessment).

### 3.2 Out of scope

| Item | Reason |
|---|---|
| User accounts, authentication, persistence or a database | Not needed for a calculator; adds attack surface and review burden. |
| Server-side calculation history | History is a session convenience, kept in the browser only. |
| Historical rates, charts, rate alerts, real-time quotes | Currency mode converts at the latest published daily reference rate only. |
| More currencies or additional rate providers | The chosen provider's roughly 30 currencies are sufficient. |
| Cryptocurrencies, precious metals | The chosen data source publishes fiat reference rates only. |
| Memory registers (M+, MR), programmer mode, graphing, matrices, complex numbers, unit conversion | Not requested; scope control. |
| Symbolic mathematics (exact `pi`, surds) | Irrational values are carried as high-precision decimals. |
| Internationalisation and localised number formats | English UI, `.` as decimal separator, in all modes. |
| Rate limiting and API authentication | Single-purpose demo service; noted as a limitation. |
| Hosting or deployment to a cloud provider | Docker support only. |

### 3.3 Non-goals

The product does not aim to be a computer algebra system, to match any
particular vendor calculator keystroke for keystroke, or to give financial
advice. Exchange rates are informational, not transactional quotes.

## 4. Users and primary scenarios

| ID | Scenario |
|---|---|
| U1 | A student evaluates `2 * (3 + 4)^2 - log(1000)` in one go, computes `log(8, 2)`, and checks angle-mode-dependent trigonometry. |
| U2 | A user adds up a restaurant bill, applies a percentage tip, and sees a correct decimal result. |
| U3 | A traveller converts 250 USD to EUR, sees the rate and its date, and swaps direction. |
| U4 | A user on a phone does all of the above one-handed with large tap targets. |
| U5 | A reviewer clones the repo, follows the README, runs the tests and reads the coverage report. |

## 5. Functional requirements

### 5.1 Application shell (G)

| ID | Requirement | Priority | Milestone |
|---|---|---|---|
| G-1 | One single-page app with a tab bar for switching modes. The tab bar lists exactly the modes that are implemented, in a fixed order (Simple, Scientific, Currency), and is shown once there is more than one; with Scientific alone the panel stands by itself. The active mode is reflected in the URL hash (`#simple`, `#scientific`, `#currency`) and restored on reload. An unknown or empty hash selects the first listed mode. | Must | M1 |
| G-2 | All calculation results come from the backend. The frontend only edits input and presents output. Digit entry, backspace and sign toggling of a typed entry count as input editing. | Must | M1 |
| G-3 | Errors from the API and from the network are shown inline, in plain language, without losing the user's input. | Must | M1 |
| G-4 | Layout works from 320 px wide up to large desktops without horizontal scrolling. | Must | M1 |
| G-5 | Light and dark appearance follow the system preference. | Must | M1 |
| G-6 | The tab bar is operable by keyboard and labelled for assistive technology. Each mode's own keyboard and accessibility requirements are X-13 and X-15 (M1), S-10 and S-14 (M2), C-12 and C-13 (M3). | Must | M1 |
| G-7 | All modes share one set of design tokens and reusable components, so appearance and behaviour are consistent. | Must | M1 |
| G-8 | Switching modes preserves each mode's in-session state. | Should | M2 (first release with two modes) |
| G-9 | A footer states the rate source and attribution while Currency mode is active. | Must | M3 |
| G-10 | The production build is served by the Go service from the same origin as the API. | Must | M1 |

### 5.2 Numeric precision (P)

Internal numerical precision and display precision are separate concerns. The
backend owns both. The frontend never rounds, parses or computes numbers.

| ID | Requirement | Priority | Milestone |
|---|---|---|---|
| P-1 | Every value is held internally as an exact rational number. Display precision is 15 significant digits and is derived from the exact value; the displayed string is never used as input to a later calculation. | Must | M1 |
| P-2 | Every calculation response contains the display string (`result`) and the exact value (`exact`). Any endpoint that accepts a number also accepts an `exact` fraction (`n` or `n/d`). Expressions may refer to the previous result as `ans`, which the client passes back as an exact value. | Must | M1 (evaluate), M2 (operations) |
| P-3 | Consecutive calculations lose no precision to display rounding. `1 ÷ 3 × 3` returns `1` in Scientific mode (as one expression, and as `1/3` followed by `ans*3`) and in Simple mode (as a keystroke sequence), although the intermediate result is displayed as `0.333333333333333`. | Must | M1 (Scientific), M2 (Simple) |
| P-4 | Results that are mathematically rational are computed exactly: `+ - * /`, integer powers, rational powers whose root is exact (`8^(1/3) = 2`), perfect roots (`sqrt(0.25) = 0.5`), integer-valued logarithms (`log(1000) = 3`, `log(8, 2) = 3`), factorials, and trigonometry at special angles in degree mode (`sin(30) = 0.5`) and at exact multiples of `pi` in radian mode (`sin(pi) = 0`). | Must | M1 |
| P-5 | Results that are not rational are carried to the precision their algorithm supports. `ln`, `log`, `exp` and powers without an exact form are computed from the exact operand in 192-bit arithmetic and rounded to 34 significant digits, so operands very close to 1 keep their digits (`ln(1 + 1e-20)` is `1e-20`, `(1 + 1e-20)^1e20` is `e`). Other results (`sqrt(2)`, `sin(1)`) are the nearest `float64`, carried as its shortest round-trip decimal (at most 17 significant digits). | Must | M1 |
| P-6 | A precision guard bounds the size of exact values: a value whose numerator or denominator exceeds 512 bits is rounded to 34 significant digits. | Must | M1 |
| P-7 | No tolerance-based snapping or per-expression special-casing exists anywhere. The only rounding is the display rounding (P-1), the numerical steps of P-5 and the guard (P-6). | Must | M1 |
| P-8 | Out-of-range magnitudes are rejected (`OUT_OF_RANGE`) instead of becoming infinity or zero. | Must | M1 |

### 5.3 Scientific mode (X), milestone M1

Scientific mode edits a single **expression** and evaluates it with correct
mathematical precedence.

| ID | Requirement | Priority |
|---|---|---|
| X-1 | An expression field accepts typing and keypad input. Keypad input inserts at the caret and uses calculator notation: the π key inserts `π`, the operator keys `÷ × −`, the root keys `√(` and `∛(`, the inverse keys `sin⁻¹(` and so on, and the Ans key `Ans`. Typed ASCII (`pi * 2`, `sqrt(4)`) is accepted unchanged and may be mixed with symbols. One backspace removes a whole function key. Negative results are drawn with `−`. | Must |
| X-2 | Supported syntax: numbers (`12`, `1.5`, `.5`, `1e3`), binary `+ - * / ^`, unary `+ -`, parentheses, postfix `%` (divide by 100) and `!` (factorial), implicit multiplication (`2(3+4)`, `2pi`, `(1+2)(3+4)`), argument separator `,`, and the notation the keypad shows, `×`, `÷`, `−`, `π`, `√`, `∛`, `sin⁻¹`, `cos⁻¹`, `tan⁻¹` and `Ans`, each equivalent to its ASCII name. | Must |
| X-3 | Precedence, highest to lowest: parentheses and function calls; postfix `!` and `%`; `^` (right associative); unary `+ -`; `*`, `/` and implicit multiplication (left associative); binary `+ -` (left associative). Hence `-2^2 = -4`, `2^3^2 = 512`, `2^-1 = 0.5`, `8/2(2+2) = 16`. | Must |
| X-4 | Logarithms: natural `ln(x)`, common `log(x)` (base 10) and **arbitrary base `log(x, base)`**, defined for `x > 0`, `base > 0` and `base != 1`. Also `log2(x)`. | Must |
| X-5 | Roots and powers: `sqrt`, `cbrt`, `abs`, `exp`, and `^` with integer, fractional and negative exponents. | Must |
| X-6 | Trigonometry: `sin`, `cos`, `tan`, `asin`, `acos`, `atan`. | Must |
| X-7 | Hyperbolic functions `sinh`, `cosh`, `tanh`. | Should |
| X-8 | Constants `pi` (or `π`) and `e`, held at 34 significant digits. | Must |
| X-9 | Angle unit toggle, DEG or RAD, default DEG. It affects `sin cos tan` inputs and `asin acos atan` outputs. Changing it removes a displayed result or error and cancels a pending request, so a result is never shown under a unit it was not calculated in. `ans` and the history are kept. | Must |
| X-10 | An Inverse toggle swaps the keypad's trigonometric keys with their inverses. Typed input is unaffected. | Should |
| X-11 | An `Ans` key inserts the previous successful result, sent to the backend as an exact value (P-2, P-3). `ans` is `0` before the first result. | Must |
| X-12 | A session history lists the last 20 evaluations with their expressions and results; selecting one restores its expression. History is cleared on reload. | Should |
| X-13 | **Keyboard.** The whole mode is usable without a pointer: all expression characters are typed directly; `Enter` evaluates; `Escape` clears; every keypad key is reachable by Tab and activated by Enter or Space; DEG/RAD, Inverse, History and Ans are keyboard-operable controls. | Must |
| X-14 | Evaluation is explicit (equals or `Enter`); the app does not evaluate on every keystroke. Syntax errors report a message and the character position, and the field marks the position. | Must |
| X-15 | **Accessibility.** Controls have accessible names (including keys such as "natural logarithm"), the result is announced through an `aria-live` region, errors through `role="alert"`, focus stays in the field after keypad insertion, and contrast meets WCAG 2.2 AA in both colour schemes. | Must |
| X-16 | On touch devices the expression field does not open the system keyboard by default (the keypad is the input); a keyboard key switches to the system keyboard. | Should |

### 5.4 Simple mode (S), milestone M2

Simple mode uses the **immediate-execution** model of conventional pocket and
OS calculators: each binary operator is applied as soon as the next operator or
equals is pressed, so `2 + 3 × 4 =` yields `20`. Operator precedence is a
Scientific-mode feature, and the mode labels make the difference clear.

| ID | Requirement | Priority |
|---|---|---|
| S-1 | Digit keys 0-9 and a decimal point build the entry. Leading zeros are normalised (`007` shows `7`). A second decimal point in one entry is ignored. Entries are limited to 16 digits. | Must |
| S-2 | Binary operators: add, subtract, multiply, divide. Pressing an operator after a pending one replaces the pending operator. Chained operators apply left to right. | Must |
| S-3 | Equals applies the pending operation. Pressing equals again repeats the last operation with the last operand (`2 + 3 = =` shows `8`). | Should |
| S-4 | Unary keys: percent, square root, square (x squared), reciprocal (1/x) and sign toggle. | Must |
| S-5 | Percent follows the conventional rule: after `a + b` or `a - b` it means "b percent of a" (`200 + 10 %` shows operand `20`, then `=` gives `220`); after `a × b` or `a ÷ b`, or with no pending operator, it means `b / 100`. | Must |
| S-6 | C clears everything. CE clears the current entry only. Backspace removes the last digit of a typed entry; a new digit replaces a computed result. | Must |
| S-7 | The display shows the current entry or result prominently and a secondary line with the pending expression (for example `12 +`). | Must |
| S-8 | Division by zero, square root of a negative number and out-of-range results show a clear message and leave the calculator usable: the next digit starts a fresh entry. | Must |
| S-9 | Results are displayed with up to 15 significant digits. Very large or small values switch to scientific notation (`1.5e+30`). | Must |
| S-10 | **Keyboard.** Digits, `.`, `+ - * /`, `Enter` or `=`, `Backspace`, `Escape` (clear) and `%` operate the calculator; every on-screen key is reachable by Tab and activated by Enter or Space. | Must |
| S-11 | Every calculation is a backend call. While a call is in flight, further key presses are queued in order so state never races. | Must |
| S-12 | Sign toggle edits a typed entry directly and asks the backend (`negate`) to negate a computed result. | Must |
| S-13 | When a computed result is used as an operand, the frontend sends its `exact` value, not its displayed string (P-3). `1 ÷ 3 × 3 =` shows `1`. | Must |
| S-14 | **Accessibility.** Keys have accessible names ("divide", "square root"), the display is an `aria-live` region, errors use `role="alert"`, and contrast meets WCAG 2.2 AA in both colour schemes. | Must |

### 5.5 Currency mode (C), milestone M3

| ID | Requirement | Priority |
|---|---|---|
| C-1 | The user enters an amount, chooses a source currency and a target currency, and sees the converted amount. | Must |
| C-2 | The list of selectable currencies comes from the backend (code and name). | Must |
| C-3 | A swap button exchanges source and target. | Should |
| C-4 | The result area shows the unit rate (`1 USD = 0.93423 EUR`), the date the European Central Bank published the rates, when the service last retrieved them (two separate, labelled facts) and the source. The rates are described as daily reference rates and never as live or real-time prices. | Must |
| C-5 | When rates are served from a stale cache because the provider is unreachable, the UI says so and shows both the rate date and the time of the last successful retrieval. When no usable rates exist, the UI shows an error with a Retry action. | Must |
| C-6 | Conversion updates automatically after the user stops typing (300 ms debounce); a currency change, swap, Enter or Retry sends at once. Superseded requests are cancelled, and a late answer can never overwrite a newer one, including when the inputs change from A to B and back to A. | Should |
| C-7 | The last selected currency pair is remembered in the browser. Defaults are USD to EUR. | Should |
| C-8 | One amount policy in the form and the service (section 8.1): surrounding spaces ignored; 1 to 15 digits before the decimal point and at most 6 after it; `.5` and `250.` accepted; no sign, exponent, thousands separator or inner space. An empty field is idle. Invalid input shows inline validation linked to the field and sends no request. | Must |
| C-9 | The service rounds the result once, from the exact value, to the target currency's minor units (2 digits for USD, 0 for JPY) and the unit rate to 6 significant digits; the browser only adds thousands separators and never rounds. | Should |
| C-10 | Converting a currency to itself is allowed and returns the amount at rate 1. | Should |
| C-11 | Loading, error and stale states are visually distinct and announced to assistive technology. | Must |
| C-12 | **Keyboard.** Amount, both selectors, swap and Retry are reachable in a logical order and operable by keyboard alone. | Must |
| C-13 | **Accessibility.** Inputs have labels, validation messages are associated with the amount field, results are announced through an `aria-live` region, and contrast meets WCAG 2.2 AA in both colour schemes. | Must |
| C-14 | A result is always shown with the amount and currencies it was calculated for. While a request for different inputs is pending the previous result stays, marked as updating and left out of announcements; it is never presented under the new labels. | Must |
| C-15 | A Currency mode that is hidden or not yet visited makes no request: the currency list loads on first activation, and the debounce timer and the automatic retry when the browser comes back online act only while the mode is active. | Should |

### 5.6 Backend API (A)

| ID | Requirement | Priority | Milestone |
|---|---|---|---|
| A-1 | Versioned REST API under `/api/v1` with JSON bodies. Availability by milestone: `GET /health` and `POST /evaluate` (M1), `POST /operations` (M2), `GET /currencies` and `POST /convert` (M3). The contract is in [ARCHITECTURE.md](ARCHITECTURE.md#6-api-contract). | Must | per endpoint |
| A-2 | `POST /operations` supports `add`, `subtract`, `multiply`, `divide`, `power`, `sqrt`, `percent` and `negate`. | Must | M2 |
| A-3 | Numbers travel as decimal strings so no precision is lost in transit; exact values travel as fraction strings. Numeric JSON values are also accepted on input. | Must | M1 |
| A-4 | Validation rejects malformed JSON, unknown fields, wrong operand counts, invalid numbers, oversized bodies, unsupported content types and unknown currencies, each with a specific error code. | Must | M1, extended per endpoint |
| A-5 | Every error returns the same envelope: `{"error": {"code", "message", ...}}` with a correct HTTP status. Errors never leak stack traces or internals. | Must | M1 |
| A-6 | Results do not depend on server locale or time zone. | Must | M1 |
| A-7 | Exchange rates are fetched from an external provider, cached in memory with a time to live, refreshed lazily, coalesced so concurrent requests cause one upstream call, and served stale for a bounded period if the provider fails. | Must | M3 |
| A-8 | Configuration through environment variables with safe defaults. | Should | M1 (core), M3 (rates) |
| A-9 | Structured request logs with request IDs, panic recovery, and graceful shutdown on SIGINT and SIGTERM. | Should | M1 |
| A-10 | The same binary can serve the built frontend, so the app is deployable as one unit. | Should | M1 |
| A-11 | Request and response examples for each endpoint are kept as shared fixtures that both backend and frontend tests read, so the two sides cannot drift apart silently. | Should | M1, extended per endpoint |
| A-12 | Docker image: one multi-stage `Dockerfile` that builds and runs the whole app as a non-root container with a health check. A Docker-specific problem never blocks the core deliverable. | Should | M1, re-verified M3 |

## 6. User experience

### 6.1 Information architecture

```
+--------------------------------------------------+
|  Calculator            [ Simple | Scientific | Currency ]
+--------------------------------------------------+
|                                                  |
|   Active mode panel (display + keypad or form)   |
|                                                  |
+--------------------------------------------------+
|  Footer: mode-specific notes and attribution     |
+--------------------------------------------------+
```

The tab bar is the only navigation and lists the modes that exist. It is a
WAI-ARIA tablist: Left and Right arrows move between tabs, Home and End jump
to the first and last, and the panel is labelled by its tab.

### 6.2 Scientific mode layout

From 480 px upward (the sketch shows the function keys in grid order):

```
+-----------------------------------------------------+
| DEG | RAD    Inv    History                          |
| [ expression field, single line, scrolls ]          |
| result line (or error message)                      |
+-----------------------------------------------------+
| sin   cos   tan   ln   |  (    )    ,    ⌫          |
| log   logᵇ  xʸ    √    |  7    8    9    ÷          |
| x!    π     e     %    |  4    5    6    ×          |
| 10ˣ   eˣ    Ans   sinh |  1    2    3    −          |
| cosh  tanh  ∛     |x|  |  0    .    C    +          |
| log₂                   |  [          =          ]    |
+-----------------------------------------------------+
```

The `logᵇ` key inserts `log(` and the comma key separates the base, giving
`log(x, base)`. Below 480 px the function keys collapse into a second page
toggled by a "More" key (and a "Back" key), so each key stays at least 44 by 44
CSS pixels: the first page ends with `Ans` and `More`, the second page holds
`sinh cosh tanh ∛ |x| log₂`. Those keys can also be typed. On touch devices a
"Keyboard" toggle appears next to History (X-16). The Inv toggle changes
`sin cos tan` to `sin⁻¹ cos⁻¹ tan⁻¹`.

### 6.3 Simple mode layout (M2)

Keys carry the same symbols as the Scientific keypad (`× ÷ − √`). The
four-column card uses the shared components and tokens with a 28rem maximum width.

```
+-----------------------------+
|                    12 ×     |  <- pending expression (secondary)
|                  3141       |  <- entry or result (primary, auto-shrinks)
+-----------------------------+
|  %    CE    C    ⌫          |
|  1/x  x²    √     ÷         |
|  7    8     9     ×         |
|  4    5     6     −         |
|  1    2     3     +         |
|  ±    0     .     =         |
+-----------------------------+
```

### 6.4 Currency mode layout (M3)

From 480 px upward the two currency selects sit side by side with the Swap button
between them; below 480 px they stack with Swap centred between them.

```
+-------------------------------------------------------+
| Amount                                                |
| [ 250                                  ]              |
| From                           To                     |
| [ USD - US Dollar v ]  [Swap]  [ EUR - Euro        v ]|
|                                                       |
|                                          250 USD =    |
|                                       233.56 EUR      |
|                                  1 USD = 0.93423 EUR  |
|   ECB reference rates published 2026-12-16.           |
|   Last retrieved 2026-12-17 09:14 UTC.                |
|   [stale notice, or error, with Retry]                |
+-------------------------------------------------------+
| Rates: European Central Bank daily reference rates    |
| via Frankfurter. Not real-time or tradable quotes.    |
+-------------------------------------------------------+
```

The result panel is drawn only from the response, so it always carries the amount and
currencies it was calculated for. While a newer answer is awaited it stays
at full contrast and
marked as updating.

### 6.5 Interaction states

| State | Behaviour |
|---|---|
| Idle | Normal display. |
| Calculating | Subtle busy indicator; keys remain responsive; no layout shift. |
| Error | Message below or in the display area, `role="alert"`; the entry or expression remains editable; the next input clears the error. |
| Stale rates | Non-blocking notice with the rate date. |
| Unavailable rates | Blocking error in the result area with Retry. |
| Service unreachable | Same as a backend error with a distinct message ("Cannot reach the calculator service"). |

### 6.6 Visual design

- Neutral, high-contrast palette defined as shared CSS custom properties, with
  a light and a dark scheme following `prefers-color-scheme`.
- System font stack, tabular numerals in displays so digits do not jitter.
- Operator keys visually distinct from digit keys, equals as the primary
  action. Minimum key size 44 by 44 CSS pixels.
- Respect `prefers-reduced-motion`. Only transitions of 150 ms or less are used.

### 6.7 Accessibility

Target WCAG 2.2 level AA: text contrast of at least 4.5:1, visible focus
indicators, logical focus order, labelled controls, results announced through
an `aria-live` region, errors through `role="alert"`, no information conveyed
by colour alone, and the whole app usable without a pointer. Each mode states
and tests its own keyboard and accessibility requirements (X-13 and X-15,
S-10 and S-14, C-12 and C-13).

### 6.8 Microcopy

Errors are short, specific and free of jargon. Examples: "Cannot divide by
zero", "Square root is not defined for negative numbers", "Logarithm base must
be positive and not 1", "Unexpected ')' at position 7", "Exchange rates are
unavailable right now. Try again." Error codes are for developers and tests,
not for users.

## 7. Non-functional requirements

| ID | Area | Requirement |
|---|---|---|
| N-1 | Precision | As defined in section 5.2. |
| N-2 | Range | Nonzero magnitudes outside `[1e-308, 1e308)` are rejected with `OUT_OF_RANGE`. |
| N-3 | Performance | Local API latency for calculations is under 50 ms at the 95th percentile. The initial JavaScript payload is under 200 kB gzipped, with modes loaded on demand. Keypresses give visual feedback within 100 ms. These are targets and are reported as measured, not assumed. |
| N-4 | Resource safety | Expression length, nesting depth, operand size, exponent size and request body size are bounded so no input can cause unbounded CPU or memory use. Limits are in section 8.1. |
| N-5 | Reliability | Provider outages degrade Currency mode gracefully (stale data, clear errors). Simple and Scientific never depend on anything beyond the local backend. |
| N-6 | Security | No `eval` or dynamic code execution; strict JSON decoding; request size limits; security headers (`X-Content-Type-Options`, `Referrer-Policy`, a restrictive `Content-Security-Policy` for the static site); no secrets in the repository or client; third-party dependencies kept minimal and pinned by lockfile. |
| N-7 | Privacy | No cookies, accounts, analytics or tracking. Logs record method, path, status, duration and request ID, never request bodies. |
| N-8 | Compatibility | Latest two versions of Chrome, Edge, Firefox and Safari, plus iOS Safari and Android Chrome. Server runs on Windows, macOS and Linux. |
| N-9 | Maintainability | Layered design with one-way dependencies enforced by tests and lint rules, small focused packages and modules, idiomatic Go and TypeScript, strict TypeScript, linters and formatters clean, comments that explain why rather than what. |
| N-10 | Modularity | A mode can be added or changed by touching only its own files plus a small, documented set of registration points (architecture section 7). Modes do not import each other. |
| N-11 | Testability | Time, HTTP provider and API client are injected so tests are deterministic and never touch the network. |
| N-12 | Test coverage | Targets: at least 90% statement coverage for backend domain packages (`calc`, `expr`, `currency`, `httpapi`), at least 85% overall for the frontend. Actual figures are measured and reported; a missed target is documented with reasons, never hidden. |
| N-13 | Documentation | README, ARCHITECTURE and PRD are updated in the same change as any behaviour that affects them, so each point in the history is accurately documented. |
| N-14 | Portability | Documented setup works on Windows PowerShell and POSIX shells. |
| N-15 | Operability | Health endpoint, structured logs, graceful shutdown, configuration by environment. |

## 8. Edge cases and expected behaviour

Rows list the display string (`result`). Where a value is exact, its `exact`
form is noted.

### 8.1 Limits

| Limit | Value |
|---|---|
| Request body | 16 KiB |
| Expression length | 512 characters |
| Parenthesis or call nesting depth | 64 |
| Operand string length (decimal or fraction) | 400 characters |
| Operand value and decimal exponent (`1e400`) | a value outside `[1e-308, 1e308)`, or a decimal exponent above 400 in magnitude, is `INVALID_OPERAND` |
| Exact integer exponent for `^` | at most 1000 in magnitude |
| Exact rational exponent for `^` | denominator at most 64, numerator at most 1000 in magnitude |
| Factorial argument | integer from 0 to 170 |
| Exact value size | 512 bits per numerator or denominator, then rounded to 34 significant digits |
| Currency amount (M3) | 0 to 999,999,999,999,999.999999: 1 to 15 integer digits, at most 6 decimals, plain unsigned decimal text, surrounding spaces ignored (`.5` and `250.` are valid) |
| Currency result (M3) | rounded once to the target currency's minor units (2 digits; 0 for JPY, KRW, ISK); unit rate to 6 significant digits |
| Simple-mode entry length (M2) | 16 digits |

### 8.2 Precision (M1 expressions, M2 key sequences in 8.6)

| Input | Expected result |
|---|---|
| `0.1 + 0.2` | `0.3` |
| `0.1 + 0.2 - 0.3` | `0` |
| `1 / 3` | `0.333333333333333`, exact `1/3` |
| `1/3*3` | `1` |
| `2/3*3`, `1/7*7` | `2`, `1` |
| `1/3 + 1/3 + 1/3` | `1` |
| Evaluate `1/3`, then `ans*3` | `1` |
| `ans` before any result | `0` |
| `1/3 - 0.333333333333333` | `3.33333333333333e-16` (nothing is snapped) |
| `(1/3)^2` | `0.111111111111111`, exact `1/9` |

### 8.3 Arithmetic and function edge cases (Scientific)

| Input | Expected result |
|---|---|
| `5 / 0` | `DIVISION_BY_ZERO` |
| `0 ^ 0` | `1` (conventional) |
| `0 ^ -1` | `DIVISION_BY_ZERO` |
| `(-8) ^ 3` | `-512` |
| `8 ^ (1/3)`, `27 ^ (2/3)`, `4 ^ 0.5` | `2`, `9`, `2` (exact) |
| `(-8) ^ (1/3)` | `-2` (real odd root) |
| `(-8) ^ 0.5` | `DOMAIN_ERROR` |
| `2 ^ 0.5`, `sqrt(2)` | `1.4142135623731` |
| `sqrt(0.25)`, `cbrt(-27)` | `0.5`, `-3` (exact) |
| `√(16) + ∛(27)` | `7` (the symbols are aliases of `sqrt` and `cbrt`) |
| `sqrt(-1)` | `DOMAIN_ERROR` |
| `ln(0)`, `ln(-1)` | `DOMAIN_ERROR` |
| `ln(1)` | `0` |
| `log(1000)`, `log(1000) - 3` | `3`, `0` (exact) |
| `log(0.001)` | `-3` |
| `log(8, 2)`, `log(81, 3)`, `log(5, 5)` | `3`, `4`, `1` (exact) |
| `log(2, 8)` | `0.333333333333333` |
| `log(8, 1)`, `log(8, 0)`, `log(8, -2)` | `DOMAIN_ERROR` (invalid base) |
| `log(-8, 2)`, `log(0, 2)` | `DOMAIN_ERROR` |
| `log(8, 2, 3)`, `log()` | `SYNTAX_ERROR` (wrong argument count) |
| `log2(8)` | `3` |
| `asin(2)` | `DOMAIN_ERROR` |
| `sin(30)`, `sin(30)*2 - 1` in DEG | `0.5`, `0` (exact) |
| `cos(60)`, `cos(90)`, `sin(180)` in DEG | `0.5`, `0`, `0` (exact) |
| `tan(45)` in DEG | `1` |
| `tan(90)` in DEG | `DOMAIN_ERROR` (undefined) |
| `sin(45)` in DEG | `0.707106781186548` |
| `asin(1)`, `asin(0.5)`, `acos(0.5)`, `atan(1)` in DEG | `90`, `30`, `60`, `45` (exact) |
| `sin⁻¹(0.5)`, `cos⁻¹(0.5)`, `tan⁻¹(1)` in DEG | `30`, `60`, `45` (aliases of `asin`, `acos`, `atan`) |
| `10 ÷ 4 − 1`, `2 × π ÷ π` | `1.5` (exact `3/2`), `2` |
| `sin(pi)`, `cos(pi/2)` in RAD | `0`, `0` (exact: `pi` is tracked as an exact multiple of itself; nothing is snapped) |
| `tan(pi/2)` in RAD | `DOMAIN_ERROR` (undefined) |
| `sin(pi + 0)`, `sin(pi * 1)`, `sin(abs(-pi))` in RAD | `0` (identity operations keep the exact multiple of `pi`) |
| `ln(1 + 1e-20)` | `1e-20` |
| `log(2, 1 + 1e-20)` | `69314718055994500000` (about `6.93147180559945e19`) |
| `(1 + 1e-20)^1e20` | `2.71828182845905` |
| `exp(710)` | `OUT_OF_RANGE` |
| `sin(3.14159265358979)` in RAD | `3.23846264338328e-15` (reduced with high-precision `pi`) |
| `5!`, `0!` | `120`, `1` |
| `3.5!`, `(-1)!` | `DOMAIN_ERROR` |
| `171!` | `OUT_OF_RANGE` |
| `10 ^ 308`, `10 ^ 400` | `OUT_OF_RANGE` |
| `50%` | `0.5` |
| `-2 ^ 2` | `-4` |
| `2 ^ 3 ^ 2` | `512` |
| `2 ^ -1` | `0.5` |
| `2(3+4)` | `14` |
| `2pi` | `6.28318530717959` |
| `2e3` | `2000` (exponent notation) |
| `2e` | `5.43656365691809` (2 times e) |
| `1/2(3)` | `1.5` (left associative) |
| `8/2(2+2)` | `16` |

### 8.4 Syntax and input edge cases

| Input | Expected result |
|---|---|
| Empty or whitespace-only expression | `SYNTAX_ERROR`, "Enter an expression" |
| `2 +` | `SYNTAX_ERROR` at the end of input |
| `(1 + 2` | `SYNTAX_ERROR`, unmatched `(` with position |
| `1 + 2)` | `SYNTAX_ERROR`, unexpected `)` with position |
| `2 ** 3` | `SYNTAX_ERROR` (use `^`) |
| `foo(2)` | `UNKNOWN_IDENTIFIER` with position |
| `sin()` | `SYNTAX_ERROR`, missing argument |
| `sin(1, 2)` | `SYNTAX_ERROR`, wrong argument count |
| `1..2`, `1.2.3` | `SYNTAX_ERROR` |
| `√9`, `∛8` (no parentheses) | `SYNTAX_ERROR`, "Expected '('" at position 0 |
| More than 512 characters, or nesting over 64 | `EXPRESSION_TOO_COMPLEX` |
| Invalid `ans` value in the request | `INVALID_OPERAND` |
| Unknown JSON field, malformed JSON, missing field | `INVALID_REQUEST` |
| `angleUnit` other than `degrees` or `radians` | `INVALID_ANGLE_UNIT` |
| Non-JSON content type | `UNSUPPORTED_MEDIA_TYPE` |
| Body over 16 KiB | `PAYLOAD_TOO_LARGE` |

### 8.5 Operations API edge cases (M2)

| Input | Expected result |
|---|---|
| Wrong operand count for the operation | `INVALID_OPERAND_COUNT` |
| Operand `abc`, `""`, `NaN`, `Infinity`, `1e500` | `INVALID_OPERAND` |
| Unknown operation name | `UNKNOWN_OPERATION` |
| `divide` `["1", "3"]` | `result` `0.333333333333333`, `exact` `1/3` |
| `multiply` `["1/3", "3"]` | `result` `1`, `exact` `1` |
| `percent` `["200", "10"]` | `20` (10 percent of 200) |
| `percent` `["50"]` | `0.5` |
| `negate` `["1/3"]` | `result` `-0.333333333333333`, `exact` `-1/3` |
| `sqrt` `["-4"]` | `DOMAIN_ERROR` |

### 8.6 Simple mode key sequences (M2)

| Sequence | Expected behaviour |
|---|---|
| `2 + 3 × 4 =` | `20` (immediate execution) |
| `1 ÷ 3 × 3 =` | `1`; after `1 ÷ 3 ×` the display shows `0.333333333333333` |
| `2 ÷ 3 × 3 =`, `1 ÷ 7 × 7 =` | `2`, `1` |
| `1 ÷ 3 = × 3 =` | `1` |
| `1 ÷ 3 ± × 3 =` | `-1` |
| `5 + =` | `10` (uses the displayed value as the second operand) |
| `2 + 3 = =` | `8` (repeat) |
| `9 √` | `3` |
| `0 ÷ 0 =`, `1 ÷ 0 =` | "Cannot divide by zero"; next digit starts a new entry |
| `200 + 10 % =` | `220` |
| `50 × 10 % =` | `5` |
| `.5 + .5 =` | `1` |
| `7 ±` | `-7`, and sign toggles back |
| Typing a 17th digit | Ignored |
| `3 + × 4 =` | Operator replaced: `3 × 4 = 12` |

### 8.7 Currency edge cases (M3)

| Situation | Expected behaviour |
|---|---|
| Unknown currency code | `UNSUPPORTED_CURRENCY`, UI keeps the previous valid selection |
| Code that is not three letters | `UNSUPPORTED_CURRENCY` without contacting the provider |
| Lowercase code (`usd`) | Accepted and normalised to upper case |
| Negative, non-numeric, signed, exponent (`1e3`), thousands separator (`1,000`) or inner space amount | `INVALID_AMOUNT`; UI validates first and sends nothing |
| 16 integer digits, or 7 decimals | `INVALID_AMOUNT`; UI validates first and sends nothing |
| `.5`, `250.` | Valid (`0.5` and `250`); the amount is echoed as sent |
| `.`, empty, or whitespace only | `INVALID_AMOUNT` in the service; the form treats empty as idle and sends nothing |
| `" 250 "` (surrounding spaces) | Valid; spaces are removed and the amount is echoed as `250` |
| Amount `0` | Result `0.00` (`0` for JPY), rate still shown |
| Result worth less than one minor unit | Rounded to `0.00` or `0.01`; the unit rate carries the precision |
| `from` equals `to` | Rate `1`, result is the amount rounded to the currency's minor units |
| Rate date older than the retrieval time (weekend, holiday) | Not stale; both dates are shown, labelled |
| Provider down, cache younger than 7 days | Served with `stale: true`, the rate date and the retrieval time |
| Provider down, no cache or cache older than 7 days | `RATES_UNAVAILABLE` (503) |
| Provider returns malformed or incomplete data | Treated as a provider failure; previous cache retained |
| Many concurrent requests when the cache is cold | One upstream request; the others wait for it |
| Fast typing in the amount field | Earlier requests cancelled; only the latest result is shown |
| Inputs change from A to B and back to A while the first answer for A is still in flight | The late answer is ignored; only the newest request writes |
| Inputs change while a request is pending | The previous result stays, marked as updating, under its own labels; it is never shown under the new amount or currencies |
| Mode hidden or never visited | No request is made; the list loads on first activation |
| Provider unreachable (outage test) | Application `GET /health` stays 200; `convert` answers `RATES_UNAVAILABLE` (503), or `stale: true` within 7 days |

## 9. Acceptance criteria

### 9.1 Milestone acceptance

A milestone is accepted when all its Must requirements pass, its Should
requirements pass or have a documented deferral, the documents describe exactly
what exists, and the checks below pass.

**M1: foundation and Scientific mode**

- Every row of sections 8.2, 8.3 and 8.4 produces the stated result through
  the real backend, and through the UI for a representative subset.
- `1/3*3` shows `1`, and `1/3` followed by `ans*3` shows `1` in the UI.
- `log(x, base)` works for integer-valued, fractional and invalid cases.
- DEG and RAD give correct trigonometric values for 0, 30, 45, 60 and 90
  degrees and their radian equivalents.
- Keyboard-only run-through: expression entry, every keypad key, toggles, history
  and evaluation (X-13); the tab bar (G-6) is exercised in tests with fake modes
  while only one mode exists.
- Screen-reader semantics checked: names, live regions, alerts (X-15).
- Layout verified at 320, 768 and 1280 px in light and dark schemes.
- The shared foundation exposes the extension points of architecture section 7
  and the architecture test passes.
- The Docker image builds, starts, passes its health check and serves the app.
  A Docker-specific failure is recorded as a known issue and does not block
  this milestone.

**M2: Simple mode**

- Every sequence in section 8.6 and every row of section 8.5 produces the
  stated result through the real backend.
- `1 ÷ 3 × 3 =` shows `1` (S-13, P-3) and a frontend test proves the exact
  value, not the display string, is sent for the second operation.
- Keyboard-only run-through of all keys and the tab bar (S-10); accessibility
  checks (S-14); layout at 320 px.
- Scientific mode regression suite still passes; mode switching preserves
  state (G-8).

**M3: Currency mode and final integration**

- With the real provider, a conversion returns a plausible, dated rate; with the
  provider simulated as unreachable, stale and unavailable states behave as
  specified; a cold cache under concurrent load makes exactly one upstream
  request.
- Keyboard-only run-through of the Currency form (C-12); accessibility checks
  (C-13).
- Regression tests exist for: the amount policy on both sides with the same
  cases (C-8); a result never shown under other labels (C-14); a late answer
  never overwriting a newer one, including A to B to A (C-6); a hidden or
  unvisited mode making no request (C-15).
- Docker: with the real provider reachable from the container, `currencies` and
  `convert` return real, dated data. With `RATES_BASE_URL` pointed at an
  unreachable address, `convert` answers `RATES_UNAVAILABLE` (or `stale: true`
  after a prior success) while `GET /health` stays 200 and the container stays
  healthy. Provider availability and application health are checked separately.
- Full regression of all three modes and all endpoints.
- Final coverage reports from real runs are available as CI artifacts for the
  reviewed commit.
- Documents are final and consistent; Docker is re-verified with all modes.
- The combined CI workflow has passed, with any external-provider failure
  distinguished from a deterministic regression. Personal visual acceptance
  remains separate from automated verification.

**Integrated verification record (2026-12-17)**

[CI run 50014085583](https://github.com/ekamal22/Calculator/actions/runs/50014085583) passed all four jobs on application
baseline `e536e05d1c7673176c8524714350cfde3fe4e386`. The subsequent
documentation-only revision (`cf98269`) also passed all four jobs in
[CI run 50019070164](https://github.com/ekamal22/Calculator/actions/runs/50019070164). See the
[README integrated results](README.md#integrated-verification-results)
for measured coverage and downloadable evidence.

| Acceptance area | Evidence | Status |
|---|---|---|
| M1, M2 and M3 automated regression | Native tests on Windows and Ubuntu; 585 frontend tests and all backend packages pass | Passed |
| Precision and REST acceptance | Exact continuation in both calculator modes; all three HTTP acceptance suites pass | Passed |
| N-12 coverage targets | Backend domain packages 96.7%, 96.2%, 97.5%, 94.8%; frontend statements 96.82% | Passed |
| G-4 and G-5 responsive layout and themes | Chromium smoke checks at 320, 768 and 1280 px in light and dark, all modes | Passed in tested browser |
| G-6, X-13, X-15, S-10, S-14, C-12 and C-13 | Keyboard, tab navigation, focus, live-region and hidden-mode checks; axe-core and ARIA inspection | Historical keyboard and tab checks passed; five additional findings addressed by follow-up changes and regression checks; screen reader not tested |
| Currency resilience and Docker | Native and container outage/recovery checks, concurrent refresh, live provider, non-root and health checks | Passed |
| Browser touch emulation | Chrome 158: 4,584 checks; WebKit 26.6: 2,768 checks (WebKit emulation is not Safari) | Passed, zero failures |
| Physical touch-device use | Redmi Note 13 Pro, Android 16, Chrome 158, real touches over USB debugging, portrait and landscape: 380 checks, 234 taps | Passed, zero failures; iOS device not tested |
| Total extended verification | 7,732 checks across the three rows above; see the [README](README.md#local-browser-and-device-checks) | Zero failures |
| Accessibility follow-up | Accessible labels, valid tab-panel references, updating contrast and 390 px at 200% root text size; [CI run 50031501175](https://github.com/ekamal22/Calculator/actions/runs/50031501175) | Passed in automated regression; earlier device runs not repeated |
| Personal visual and functional acceptance | Separate from automated verification | Pending |

The final accessibility revision (`8eee909`) passed all four jobs in
[CI run 50031501175](https://github.com/ekamal22/Calculator/actions/runs/50031501175): 587 frontend tests,
95.8% backend coverage and 96.69% frontend statement coverage.
See [the verification report](reports/verification.md) for archived evidence.

The recorded automated results do not constitute personal acceptance or a
claim of complete accessibility conformance. Actual screen-reader testing and
testing on an iOS device were not performed.

### 9.2 Cross-mode precision acceptance (P-3)

| Check | Scientific (M1) | Simple (M2) |
|---|---|---|
| `1 ÷ 3 × 3` returns `1` | Expression `1/3*3`, and `1/3` then `ans*3` | Key sequence `1 ÷ 3 × 3 =` |
| Intermediate display is rounded | `0.333333333333333` | `0.333333333333333` |
| Backend regression test | Evaluate endpoint, including the `ans` path | Operations endpoint with `exact` operands |
| Frontend regression test | `ans` is sent as `exact`, not as the display string | The second operation receives `exact`, not the display string |
| Result is not snapped | `1/3 - 0.333333333333333` shows `3.33333333333333e-16` | Same through the operations endpoint |

### 9.3 Assessment traceability matrix

| Sezzle requirement | Covered by | Verified by |
|---|---|---|
| Addition, subtraction, multiplication, division | X-2, S-2, A-2 | Backend unit tests, Scientific and Simple UI tests |
| Optional: exponentiation | X-2 (`^`), X-5, A-2 | Backend and UI tests |
| Optional: square root | X-5, S-4, A-2 | Backend and UI tests |
| Optional: percentage | X-2, S-5, A-2 | Backend and UI tests |
| React frontend, TypeScript preferred | N-9, architecture section 5 | Strict `tsc` build |
| Intuitive UI for input and results | Section 6, G-1, S-7, X-1 | Manual walkthrough, component tests |
| Input validation and error handling (frontend) | G-3, S-8, X-14, C-8, C-11 | Component tests |
| Responsive design with basic mobile support | G-4, section 6 | Chromium smoke checks at 320, 768 and 1280 px; one physical Android phone checked, iOS device not tested |
| REST API | A-1 | Handler tests, manual requests |
| Go backend | Architecture section 4 | Build and tests |
| Endpoints for calculator operations | A-1, A-2 | Handler tests |
| Input validation and edge-case handling (backend) | A-4, section 8 | Table-driven tests |
| JSON results | A-1, A-3, A-5 | Handler tests |
| Clean, idiomatic, readable code | N-9 | `gofmt`, `go vet`, ESLint, review |
| Unit tests for key functionality, both layers | N-11, N-12 | `go test`, `vitest` |
| Documentation: setup, API usage, design rationale | N-13 | README, ARCHITECTURE, PRD |
| Optional Docker | A-12 | `docker build` and `docker run` smoke test |
| Git repository with frontend and backend | Section 10 | Repository inspection |
| README with setup, API examples, design decisions | N-13 | README review |
| Unit tests and coverage report | N-12 | Coverage reports from real runs |
| Dockerfile (optional) | A-12 | As above |
| Additional: scientific capabilities, logarithms, parentheses, precedence | Sections 5.3 and 5.2 | Sections 8.2 to 8.4 |
| Additional: simple and currency modes | Sections 5.4 and 5.5 | Milestone acceptance above |

## 10. Delivery plan and milestones

Delivery is incremental. The repository history has one commit per milestone,
and each commit is a working, tested, documented state of the product that
builds and runs on its own.

| Milestone | Content | Definition of done |
|---|---|---|
| **M1: Scientific mode and shared foundation** | README, ARCHITECTURE and PRD. Repository structure. Backend: `apperr`, `calc` (numeric model, math functions), `expr`, `httpapi` core (router, middleware, strict decoding, error mapping, static serving), `config`, `cmd/server`, endpoints `health` and `evaluate`. Frontend: shell, mode tabs and registry, API layer, shared components, design tokens, test utilities, Scientific mode. Contract fixtures. Architecture test. Dockerfile. Backend and frontend tests for all of it. | Section 9.1 (M1) passes: tests green, lint, type check and build clean, verified in a browser against the real backend, Docker attempted, documents describe exactly what exists. |
| **M2: Simple mode** | Backend: operations (`calc` dispatch, percent, negate) and the `operations` endpoint. Frontend: Simple mode (plan and settle engine, keypad, keyboard map). Contract fixtures for operations. Documentation updates. | Section 9.1 (M2) passes, plus regression of M1. |
| **M3: Currency mode and final integration** | Backend: `currency` (provider, cache, conversion), endpoints `currencies` and `convert`, rate configuration. Frontend: Currency mode. Final documentation, final coverage reports, Docker re-verified, complete assessment verification. | Section 9.1 (M3) passes, plus full regression. |

Because modes share only the foundation and a small set of registration
points, M2 and M3 are independent of each other and could be developed in
parallel after M1 (architecture section 7).

## 11. Assumptions, constraints and dependencies

| # | Item |
|---|---|
| 1 | The assessment recommends 2 to 4 hours of effort; the extra modes exceed that, so core correctness and tests take priority over breadth if time is constrained. |
| 2 | Frankfurter (European Central Bank reference rates) remains available without an API key and keeps its response shape. It publishes on working days, so weekend rates equal the last working day's rates. |
| 3 | About 30 currencies are supported, as published by the provider. The list is read at runtime, never hard-coded. |
| 4 | Go 1.27.x, Node 24.x and npm 11.x are installed (verified). Docker is optional for reviewers. |
| 5 | The frontend toolchain (React, Vite, TypeScript, Vitest, Testing Library) is used at current stable versions, pinned by lockfile after a compatibility check at install time. |
| 6 | The service is a stateless demo. A single instance with an in-memory cache is sufficient. |
| 7 | Network access is needed for Currency mode and for installing dependencies. |

## 12. Risks

| Risk | Impact | Mitigation |
|---|---|---|
| Scope exceeds the recommended time | Quality slips | Milestones ordered by complexity and risk; each milestone is complete before the next starts. |
| Provider outage or change during review | Currency mode fails for a reviewer | Stale cache, clear error state, tested simulated failures, README states the dependency. |
| Exact rational arithmetic grows without bound | Slow or memory-hungry requests | Precision guard (P-6), operand and exponent limits, fuzz and limit tests. |
| Irrational results show float noise after cancellation | Surprising tiny residuals (for example `sqrt(2)^2 - 2`, or `sin(ans)` after `pi`) | Documented limitation; internal values are exact where mathematics allows (P-4); no snapping (P-7). |
| Expression parser edge cases | Wrong results or crashes | Hand-written grammar with exhaustive table tests and a fuzz test asserting no panics. |
| New toolchain versions incompatible with each other | Setup friction | Compatibility check at install; fall back to the previous stable release of the offending tool and record why. |
| Race detector needs a C toolchain on Windows | Concurrency tests unverifiable locally | Run `go test -race` inside a container if no local C compiler exists. |
| Docker-specific problems | Optional deliverable fails | Docker is verified early (M1); a failure is recorded without blocking the core deliverable. |
| Documentation drifts from code | Misleading reviewers | N-13; documents change in the same commit as the behaviour. |

## 13. Key design decisions

| # | Decision |
|---|---|
| 1 | Scientific mode and the shared foundation are built first because they carry the most complexity (parser, numeric model, logarithms, trigonometry); Simple and Currency reuse the foundation. |
| 2 | The backend holds exact values and returns both the display string and the exact value; clients pass the exact value back, so display rounding never feeds a calculation (section 5.2). |
| 3 | Simple mode uses immediate execution; Scientific mode uses precedence. |
| 4 | Simple mode has `x squared` and no general `x to the y` key; Scientific has the full `x^y`. The `power` operation is available in the API. |
| 5 | Logarithms: `ln`, `log` (base 10) and `log(x, base)` for any valid base. |
| 6 | Degrees are the default angle unit. |
| 7 | Stale exchange rates are served for at most 7 days, with a fresh TTL of 1 hour. |
| 8 | History is browser-session only. |
| 9 | Docker is built and verified in M1 so a problem surfaces early, but it never blocks the core deliverable. |
