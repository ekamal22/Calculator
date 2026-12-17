# Calculator

A full-stack calculator with three modes in one app: **Simple**, **Scientific**
and **Currency**. A React and TypeScript frontend calls a Go REST service that
performs every calculation.

> **Project status:** All three modes are implemented and integrated. Combined
> automated verification passed in [CI run 50031501175](https://github.com/ekamal22/Calculator/actions/runs/50031501175),
> and 7,732 local browser, emulation and physical Android checks passed with
> zero failing checks on the earlier baseline. All five targeted accessibility
> and layout corrections passed their follow-up regression checks.
> Testing on an iOS device, actual
> screen-reader testing and personal acceptance remain pending. See
> [PRD.md](PRD.md) and [ARCHITECTURE.md](ARCHITECTURE.md) for requirements and
> architecture.

The application is delivered in three milestones, in this order:

| Milestone | Content | Status |
|---|---|---|
| M1 | Shared foundation and **Scientific mode** (`evaluate` and `health` endpoints, Docker) | Implemented and verified |
| M2 | **Simple mode** (`operations` endpoint) | Implemented; combined automated verification passed |
| M3 | **Currency mode** (`currencies` and `convert` endpoints) and final integration | Implemented; combined automated verification passed |

## Features

**Scientific mode.** Type or tap whole expressions with correct precedence and
parentheses, for example `2 * (3 + 4)^2 - log(1000)`.

- Operators `+ - * / ^`, unary signs, postfix `%` and `!`, implicit
  multiplication (`2(3+4)`, `2pi`)
- Logarithms: natural `ln`, common `log`, and any valid base with
  `log(x, base)`; also `log2`
- Trigonometry in degrees or radians, with inverse and hyperbolic functions
- `sqrt`, `cbrt`, `abs`, `exp`, constants `pi` and `e`
- `Ans` for the previous result and a history of the last 20 evaluations
- Exact results where mathematics allows: `0.1 + 0.2 = 0.3`,
  `1/3*3 = 1`, `log(8, 2) = 3`, `sin(30) = 0.5` in degrees

**Simple mode (M2).** An everyday calculator in the classic immediate-execution
style (`2 + 3 × 4 =` gives `20`). Add, subtract, multiply, divide, percent,
square root, square, reciprocal and sign toggle, with clear, clear-entry and
backspace. Full keyboard support. `1 ÷ 3 × 3 =` shows `1`: the service keeps
exact values between key presses even though the display is rounded.

**Currency mode.** Convert between about 30 currencies using European Central
Bank reference rates served through the [Frankfurter](https://frankfurter.dev)
API. These are daily reference rates, published once per working day, not
real-time market prices. The result shows the unit rate, the date the rates were
published and, separately, when the service last retrieved them. Currencies swap in
one click, and the last known rates keep working, clearly flagged as stale, if the
provider is briefly unreachable.

**Across the app.** Responsive from 320 px phones to desktops, light and dark
themes that follow the system, keyboard operation and screen-reader semantics
in every mode. Actual screen-reader use has not been tested.

## Technology

| Layer | Choice |
|---|---|
| Backend | Go (developed on 1.27), standard library only |
| Frontend | React 19, TypeScript (strict), Vite |
| Tests | `go test`; Vitest, React Testing Library |
| Styling | Plain CSS with shared design tokens and CSS Modules |
| Packaging | Multi-stage Docker image (optional) |
| Exchange rates | Frankfurter API (ECB reference rates), no API key |

## Prerequisites

- Go 1.27 or later
- Node.js 24 or later and npm 11 or later
- Docker (optional)
- Internet access for installing frontend dependencies (and for Currency mode)

## Quick start

Run the backend and the frontend in two terminals.

**Terminal 1: backend** (listens on port 8080)

```powershell
cd backend
go run ./cmd/server
```

**Terminal 2: frontend** (Vite dev server on port 5173, proxies `/api` to the backend)

```powershell
cd frontend
npm ci
npm run dev
```

Open <http://localhost:5173>. The commands are the same in a POSIX shell.

### Run with Docker

```powershell
docker build -t calculator .
docker run --rm -p 8080:8080 calculator
```

Open <http://localhost:8080>. The image serves the UI and the API from one
origin and runs as a non-root user. Docker is optional; the app runs fine
without it.

### Configuration

Environment variables, all optional:

| Variable | Default | Purpose | From |
|---|---|---|---|
| `PORT` | `8080` | Listen port | M1 |
| `STATIC_DIR` | empty | Directory with the built frontend; set automatically in Docker | M1 |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn`, `error` | M1 |
| `LOG_FORMAT` | `text` | `text` or `json` | M1 |
| `SHUTDOWN_TIMEOUT` | `10s` | Grace period when stopping | M1 |
| `RATES_BASE_URL` | `https://api.frankfurter.dev` | Exchange-rate provider | M3 |
| `RATES_TTL` | `1h` | How long fetched rates are considered fresh | M3 |
| `RATES_MAX_STALE` | `168h` | Longest a stale snapshot may be served after refresh failures | M3 |
| `RATES_TIMEOUT` | `5s` | Timeout per provider call | M3 |
| `RATES_BACKOFF` | `30s` | After a failed refresh, how long the provider is left alone (stale rates are served meanwhile) | M3 |

The `RATES_*` variables belong to Currency mode. An invalid value stops the server at
startup with a message that names the variable.
PowerShell example: `$env:PORT = "9090"; go run ./cmd/server`. With a custom
port the Vite proxy in `frontend/vite.config.ts` must point at it.

## Using the app

### Scientific mode: expression syntax

| Element | Examples |
|---|---|
| Numbers | `12`, `1.5`, `.5`, `1e3`, `2.5e-3` (exponent notation needs the `e` right after the digits) |
| Operators | `+ - * / ^`, and the keypad symbols `× ÷ −` |
| Grouping | `( )` |
| Postfix | `5!`, `50%` |
| Implicit multiplication | `2(3+4)`, `2pi`, `(1+2)(3+4)` |
| Constants | `pi` (or `π`), `e`, `ans` (or `Ans`; previous result, `0` at first); names are case-insensitive |
| Roots and powers | `sqrt` (or `√`), `cbrt` (or `∛`), `abs`, `exp`, `x^y` |
| Logarithms | `ln(x)`, `log(x)` (base 10), `log(x, base)`, `log2(x)` |
| Trigonometry | `sin cos tan`, `asin acos atan` (or `sin⁻¹ cos⁻¹ tan⁻¹`), and `sinh cosh tanh` |

Precedence, highest first: parentheses and function calls; `!` and `%`; `^`
(right associative); unary `+ -`; `* /` and implicit multiplication; binary
`+ -`. So `-2^2 = -4`, `2^3^2 = 512` and `2^-1 = 0.5`.

A sign is unary only where an operand is expected, so `2 -3` is a subtraction
and `2(-3)` is a product. `2e-3` is exponent notation (0.002), while `2 e-3`
is `2 * e - 3`. Two numbers side by side (`2 3`) are a syntax error.

**Calculator notation.** The keypad inserts the symbols it is labelled with, so
the field reads like a calculator: `π × 2 ÷ 3 − 1`, `√(9)`, `∛(8)`,
`sin⁻¹(0.5)`, `Ans × 3`. Everything the keys insert has an ASCII equivalent
that works the same (`pi * 2 / 3 - 1`, `sqrt(9)`, `cbrt(8)`, `asin(0.5)`,
`ans * 3`), typed or pasted text is left exactly as written, and the two
styles can be mixed in one expression. `√` and `∛` are functions like `sqrt`, so
they need parentheses (`√(9)`, not `√9`). One backspace removes a whole
function key such as `sin⁻¹(`. Negative results are drawn with the minus sign
`−`; the exact value sent back as `ans` is unaffected.

Logarithms need a positive argument; the base must be positive and not 1. The
`log_b` key inserts `log(`; type the argument, a comma and the base.

Angles use degrees by default; the DEG/RAD toggle switches to radians. Press
`Enter` to evaluate and `Escape` to clear. Every key is reachable with Tab, and
the expression is typed directly.

### Simple mode (M2)

Select Simple or open `#simple`. With no hash, Simple is the first mode.

| Key | Action |
|---|---|
| `0-9`, `.` | Enter a number (up to 16 digits) |
| `+ - * /` | Operators |
| `Enter` or `=` | Equals; pressing it again repeats the last operation |
| `Backspace` | Delete the last digit of a typed entry |
| `Escape` | Clear all |
| `%` | Percent. After `a + b` or `a - b` it means b percent of a; otherwise b / 100 |

CE clears the current entry, C clears everything, `±` toggles the sign.
`1/x`, `x²` and `√` perform reciprocal, square and square root. A digit
replaces a computed result, while operators carry its exact value forward.
Keys are processed in order during requests. Tab reaches every button;
Enter and Space activate the focused button.

### Currency mode

Enter an amount, pick the two currencies and the result updates about 300 ms after
you stop typing; changing a currency, pressing Swap, Enter or Retry converts at once.
The footer states the data source. The result always shows the amount and currencies
it was calculated for, never an earlier result under new labels: while a newer answer
is on its way the previous result stays, marked as updating. If rates cannot be
refreshed, the last known rates are shown with a "stale" notice, their publication
date and the time they were last retrieved, and a Retry button. If there are no usable
rates at all, an error with Retry is shown. The last pair is remembered in the browser
(default USD to EUR). The mode makes no request while its tab is hidden.

An amount is plain unsigned decimal text: 1 to 15 digits before the decimal point
and at most 6 after it (`250`, `250.`, `12.5`, `.5`). Surrounding spaces are
ignored; signs, exponents, thousands separators and spaces inside the number are
not accepted. The same rule applies in the form and in the API.

A result is rounded once, by the service, to the currency's minor units (2 digits
for most currencies, 0 for JPY, KRW and ISK). An amount worth less than one minor
unit therefore shows as `0.00` or `0.01`; the unit rate, shown to 6 significant
digits, carries the precision.

## API usage

Base path: `/api/v1`. Bodies are JSON. The full contract, error codes and
status mapping are in [ARCHITECTURE.md, section 6](ARCHITECTURE.md#6-api-contract).

| Endpoint | Purpose | Status |
|---|---|---|
| `GET /health` | Liveness | Implemented (M1) |
| `POST /evaluate` | Evaluate an expression | Implemented (M1) |
| `POST /operations` | One named operation on numbers | Implemented (M2) |
| `GET /currencies` | Supported currencies | Implemented (M3) |
| `POST /convert` | Convert an amount | Implemented (M3) |

### Numbers and precision

Every calculation response has two fields:

- `result`: the display string, at most 15 significant digits.
- `exact`: the exact value as `n` or `n/d` (for example `1/3`).

Any number you send may be a decimal string or an exact value, so a result can
be continued without losing precision. The display string is for people; send
`exact` back.

### Evaluate an expression (M1)

```bash
curl -s -X POST http://localhost:8080/api/v1/evaluate \
  -H 'Content-Type: application/json' \
  -d '{"expression":"2 * (3 + 4)^2 - log(1000)","angleUnit":"degrees"}'
```

```json
{ "expression": "2 * (3 + 4)^2 - log(1000)", "angleUnit": "degrees", "result": "95", "exact": "95" }
```

The same request in PowerShell:

```powershell
Invoke-RestMethod -Method Post -Uri http://localhost:8080/api/v1/evaluate `
  -ContentType 'application/json' `
  -Body '{"expression":"log(8, 2)"}'
```

Continue from a previous result with `ans`:

```bash
curl -s -X POST http://localhost:8080/api/v1/evaluate \
  -H 'Content-Type: application/json' \
  -d '{"expression":"1/3"}'
# result "0.333333333333333", exact "1/3"

curl -s -X POST http://localhost:8080/api/v1/evaluate \
  -H 'Content-Type: application/json' \
  -d '{"expression":"ans*3","ans":"1/3"}'
# result "1", exact "1"
```

### Named operations (M2)

The service returns the display value and the exact continuation token.

```bash
curl -s -X POST http://localhost:8080/api/v1/operations \
  -H 'Content-Type: application/json' \
  -d '{"operation":"divide","operands":["1","3"]}'
```

```json
{ "operation": "divide", "operands": ["1", "3"], "result": "0.333333333333333", "exact": "1/3" }
```

Supported operations: `add`, `subtract`, `multiply`, `divide`, `power` (two
operands), `sqrt` and `negate` (one), and `percent` (one operand `x` gives
x / 100; two operands `[base, x]` give x percent of base).

### Currencies and conversion (M3)

```bash
curl -s http://localhost:8080/api/v1/currencies

curl -s -X POST http://localhost:8080/api/v1/convert \
  -H 'Content-Type: application/json' \
  -d '{"amount":"250","from":"USD","to":"EUR"}'
```

```json
{
  "amount": "250",
  "from": "USD",
  "to": "EUR",
  "rate": "0.93423",
  "result": "233.56",
  "rateDate": "2026-12-16",
  "fetchedAt": "2026-12-17T09:14:03Z",
  "stale": false,
  "source": "European Central Bank via Frankfurter"
}
```

`rateDate` is the date the European Central Bank published the reference rates;
`fetchedAt` is when this service last retrieved them from the provider. They
differ (over a weekend `rateDate` is the previous working day). `rate` is the
unit rate to 6 significant digits and `result` is in the target currency's minor
units. There is no `exact` field: a conversion result is never fed into another
calculation. The example is a real run (rates published 2026-12-16, retrieved
2026-12-17); other values change daily. `GET /currencies` returns the supported
currencies sorted by code, with the same `rateDate`, `stale` and `source` fields.

When no usable rates exist the service answers `503` with
`{"error":{"code":"RATES_UNAVAILABLE","message":"Exchange rates are unavailable right now. Try again."}}`.
When the provider is down but a snapshot younger than `RATES_MAX_STALE` exists, the
conversion is served with `"stale": true` and the original `rateDate` and `fetchedAt`.
A malformed amount is `400 INVALID_AMOUNT` and an unknown or malformed currency code is
`422 UNSUPPORTED_CURRENCY`; both are reported before the provider is consulted.

### Errors

Every error uses one envelope. Mathematical problems are `422`, unreadable
requests are `400`. Errors in an expression carry the zero-based `position`
(counted in characters) of the offending token. For example,
`{"expression":"(1 + 2))"}` returns `422` with

```json
{ "error": { "code": "SYNTAX_ERROR", "message": "Unexpected ')' at position 7", "position": 7 } }
```

and `{"expression":"1/0"}` returns `422` with

```json
{ "error": { "code": "DIVISION_BY_ZERO", "message": "Cannot divide by zero", "position": 1 } }
```

Errors without a position (an unreadable body, a bad `angleUnit`) omit the
field. The code list is in [ARCHITECTURE.md, section 6.7](ARCHITECTURE.md#67-error-envelope).

### Health

`GET /api/v1/health` returns `{"status":"ok"}`.

## Testing and coverage

Backend, from `backend/`:

```powershell
go test ./... -cover
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out -o coverage.html
```

Frontend, from `frontend/`:

```powershell
npm test
npm run test:coverage
```

Quality gates before every milestone: `gofmt -l .` prints nothing,
`go vet ./...`, `npm run lint`, `npm run typecheck`, `npm run format` and
`npm run build` are clean, and all tests pass.

The race detector needs a C toolchain, which a default Windows setup lacks.
Without one, run it in a Linux container from the repository root:

```powershell
docker run --rm -v "${PWD}:/src" -w /src/backend golang:1.27 go test -race -count=1 ./...
```

In a POSIX shell write `"$PWD"` instead of `"${PWD}"`.

A fuzz test asserts that no input makes the expression engine panic or hang:
`go test ./internal/expr -run xxx -fuzz FuzzEvaluate -fuzztime 30s`.

See also [ARCHITECTURE.md section 8](ARCHITECTURE.md#8-testing-architecture).

### Historical M1 verification (before integration)

Measured on 2026-12-17 (Windows 11, Go 1.27.5, Node 24, Docker 29):

| Check | Result |
|---|---|
| `go test ./... -cover` | 7 packages pass. Statement coverage: `calc` 96.5%, `expr` 96.2%, `httpapi` 93.8%, `config` 100%, `apperr` 100%, `cmd/server` 77.4% |
| `go test -race` (Linux container) | pass |
| `FuzzEvaluate` | 45 s, 6.5 million executions, no failure |
| `npm test` | 11 files, 254 tests pass |
| `npm run test:coverage` | statements 97.63%, branches 94.30%, functions 98.26%, lines 99.39% |
| `gofmt`, `go vet`, `npm run lint`, `typecheck`, `format`, `build` | clean |
| Docker | the image builds (17.7 MB), runs as a non-root user and reports healthy |
| PRD sections 8.2 to 8.4 | every row checked over HTTP against the running image: 0 failures |

Coverage reports are generated by the commands above and are not committed.
Final combined reports are downloadable artifacts of the CI run for the
reviewed commit. Coverage numbers are never quoted without a run behind them.

### Historical Currency verification (before integration)

Measured on 2026-12-17 on the Currency branch (Windows 11, Go 1.27.5, Node 24, Docker 29),
before integration with Simple mode. These are historical measurements,
not final combined results.

| Check | Result |
|---|---|
| `go test ./... -cover` | 8 packages pass. Statement coverage: `currency` 97.5%, `httpapi` 94.4%, `calc` 96.5%, `expr` 96.2%, `cmd/server` 81.2%, `config` 100%, `apperr` 100% |
| `go test -race` (Linux container) | pass; the cache tests also repeated 30 times |
| Fuzzing | `FuzzEvaluate` 30 s (4.2 million executions) and `FuzzParseAmount` 30 s (1.7 million), no failure |
| `npm test` | 19 files, 485 tests pass. Statements 97.67%, branches 93.84%, functions 98.26%, lines 99.42% |
| `gofmt`, `go vet`, `npm run lint`, `typecheck`, `format`, `build` | clean. Currency chunk 9.65 kB (3.71 kB gzip), index chunk 226.03 kB (71.16 kB gzip) |
| Real provider | 30 currencies dated 2026-12-16 through the real backend and from inside the container; 250 USD to EUR is `233.56`, matching an independent exact calculation (233.5575...) from the same payload |
| Provider outage (fake provider, locally and in Docker) | fresh within the TTL; stale with the original fetch time after expiry; no provider call during the back-off; bad and empty payloads keep the previous snapshot; recovery after the back-off; cold start gives 503; 40 concurrent requests on an expired cache make exactly one upstream request |
| Unreachable provider in Docker | `convert` and `currencies` answer 503, `GET /health` answers 200 and the container is healthy |
| PRD 8.2 to 8.4 and 8.7 over HTTP | 131 and 35 checks, 0 failures |
| Docker | the image builds (17.9 MB), runs as a non-root user and reports healthy |
| Browser | 320, 768 and 1280 px in both colour schemes; keyboard order amount, From, Swap, To; no horizontal overflow at 320 px; a 26-character result wraps instead of clipping |

### Integrated verification results

Measured on 2026-12-17 in [CI run 50019070164](https://github.com/ekamal22/Calculator/actions/runs/50019070164)
at commit [`cf98269`](https://github.com/ekamal22/Calculator/commit/cf98269d049bacef83d4f8342aeaea53f45484cc).
All four jobs passed. The application source, tests, dependencies and CI
configuration are identical to commit `e536e05`, which passed all four jobs in
[CI run 50014085583](https://github.com/ekamal22/Calculator/actions/runs/50014085583);
the two commits differ only in README.md, ARCHITECTURE.md and PRD.md.

| Check | Result |
|---|---|
| Native tests on Ubuntu and Windows | Both pass; identical coverage results |
| Backend statement coverage | 95.8% overall; `calc` 96.7%, `expr` 96.2%, `currency` 97.5%, `httpapi` 94.8%, `config` 100%, `apperr` 100%, `cmd/server` 81.2% |
| Frontend tests | 585 of 585 pass across 22 files |
| Frontend coverage | Statements 96.82%, branches 92.83%, functions 99%, lines 99.23% |
| Quality gates | Go formatting, vet, Linux race tests, frontend lint, type check, formatting and production build pass |
| Fuzzing (Linux) | 2,992,757 combined executions across two 30-second runs, no failures (2,034,853 in the earlier run) |
| Production Docker | Build, non-root runtime and health checks pass |
| HTTP acceptance | Scientific, Simple and Currency suites pass with zero failures |
| Provider resilience | Native and Docker outage/recovery tests pass; 40 concurrent expired-cache requests trigger one upstream refresh |
| Live provider | Frankfurter connectivity and currency acceptance pass |
| Chromium smoke tests | All three modes at 320, 768 and 1280 px, light and dark: 18 mode/viewport/theme combinations pass, no horizontal overflow |
| GitHub Actions | 4 of 4 jobs passed |

The later documentation-only commit `7dd9213` also passed all four jobs in
[run 50028803140](https://github.com/ekamal22/Calculator/actions/runs/50028803140),
with identical coverage and 4,168,289 fuzz executions. These measurements
precede the accessibility follow-up; use the current workflow for its results.

All N-12 coverage targets are met: each specified backend package exceeds
90% and overall frontend statements exceed 85%.

Downloadable evidence from this run:

- [Ubuntu coverage](https://github.com/ekamal22/Calculator/actions/runs/50019070164/artifacts/17098113837)
- [Windows coverage](https://github.com/ekamal22/Calculator/actions/runs/50019070164/artifacts/17099428354)
- [Docker, HTTP and browser verification](https://github.com/ekamal22/Calculator/actions/runs/50019070164/artifacts/17098039716)

GitHub may require sign-in to download artifacts. These archives are retained
until 2027-03-17, as are those of the earlier run; the latest
[CI workflow](https://github.com/ekamal22/Calculator/actions/workflows/ci.yml)
also provides reports for subsequent runs.

### Local browser and device checks

Run on 2026-12-17 against the production Docker image built from commit
`cf98269`. These are local checks, separate from the CI evidence above.

| Verification method | Scope | Result |
|---|---|---|
| Chrome 158 touch emulation (Playwright) | 10 profiles (Android phones, iPhone-sized and iPad-sized viewports, device pixel ratios 1, 2 and 3), portrait and landscape, light and dark, all three modes | 4,584 checks, zero failures |
| WebKit 26.6 touch emulation (Playwright) | 6 profiles (iPhone SE-sized, iPhone 13-sized, iPad Mini-sized, 320 px, device pixel ratios 2 and 3), portrait and landscape, light and dark, all three modes | 2,768 checks, zero failures |
| Physical Xiaomi Redmi Note 13 Pro, Android 16, Chrome 158 | Real touches sent over USB debugging, portrait and landscape, 234 taps | 380 checks, zero failures |
| Total extended verification | | 7,732 checks, zero failures |

Each run checks horizontal overflow, 44 px minimum touch targets, overlapping
or covered controls, clipped text, mode switching, state preservation across
modes, a long expression and result, a 15-digit currency amount with long
currency names, and validation messages. On the phone, the dark scheme was
forced through DevTools in two of the four runs because its Chrome reported the
light scheme.

WebKit emulation uses the WebKit engine in Playwright. It is not Safari and does
not replace testing in Safari on an iOS device. Physical Android testing was
completed. Testing on an iOS device and with a real screen reader was not
performed.

These counts are historical, from the application before the subsequent
accessibility corrections. The same review identified five additional issues:
accessible names for Back and abbreviated keys, updating-result contrast,
tab panel references before first activation, and clipping at enlarged text.
The follow-up change includes visible labels in accessible names, keeps
updating text at full contrast with explicit status text, renders empty hidden
panel containers without loading unvisited modes, and allows tabs, keys and
displays to reflow. Regression checks cover these changes, including 200%
root text size at 390 px in both colour schemes. All targeted checks passed
in [CI run 50031501175](https://github.com/ekamal22/Calculator/actions/runs/50031501175). The historical physical-device
and WebKit runs have not been repeated on this revision. Full accessibility
conformance is not claimed, and personal acceptance is pending.

### Final accessibility verification and report archive

[CI run 50031501175](https://github.com/ekamal22/Calculator/actions/runs/50031501175) passed all four jobs on
[`8eee909`](https://github.com/ekamal22/Calculator/commit/8eee909db41fcdc1b253cc9c89c0b15714532170)
on 2026-12-17. The earlier integrated and local device measurements above
remain historical. The final regression results are:

| Measure | Result |
|---|---|
| Backend statement coverage | 95.8% |
| Frontend tests | 587 of 587 across 22 files |
| Frontend coverage | Statements 96.69%, branches 92.66%, functions 99%, lines 99.23% |
| Linux fuzz executions | 1,898,395 across two 30-second runs; no failures |
| Browser mode configurations | 24 of 24 passed, including 390 px at 200% root text size in both schemes |
| Updating-result minimum text contrast | Light 7.25:1; dark 8.58:1 |
| HTTP acceptance, outage recovery and live provider | Passed |

See the [verification report](reports/verification.md) for the complete
evidence index and historical physical-device verification. The
[repository releases](https://github.com/ekamal22/Calculator/releases)
provide the archived report downloads; the original CI artifacts are also
linked in the verification report. The publication revision changes
documentation and report distribution only.

## Continuous integration

[Calculator verification](https://github.com/ekamal22/Calculator/actions/workflows/ci.yml)
runs on pushes to `main`, pull requests and manual dispatch. It checks the Go
and frontend suites on Linux and Windows, generates coverage reports, runs the
race detector and fuzz tests on Linux, builds the production Docker image,
and checks the HTTP acceptance rows, simulated provider outages and a Chromium
browser smoke test. Live Frankfurter connectivity is a separate job so a
provider or network failure is distinguishable from deterministic test failures.

Open a run for the commit being reviewed and download its coverage and
verification artifacts. These include HTML coverage, Go profiles, frontend
coverage summaries, HTTP logs and screenshots at 320, 768 and 1280 pixels in
both colour schemes. The integrated results above are tied to their tested
commit. Automated browser smoke tests do not replace personal visual
acceptance, testing on an iOS device or testing with a screen reader.

To reproduce the HTTP checks locally, start the application and run the scripts
in `tests/verification/` against its base URL. The outage runner takes a built
server binary, starts its own fake provider and cleans up its processes.

## Project structure

```
backend/    Go service: apperr, calc, expr, httpapi, config, cmd/server
            (currency: rate provider, cache, conversion)
frontend/   React app: api, components, lib, styles, modes
            (simple, scientific and currency)
contract/   Request and response fixtures shared by backend and frontend tests
tests/verification/   HTTP, outage and browser verification scripts
.github/workflows/   Continuous integration; coverage and evidence artifacts
```

Modes are independent modules attached through a few registration points; the
layout and the extension points are in
[ARCHITECTURE.md, sections 3 and 7](ARCHITECTURE.md#3-repository-layout).

## Design decisions in brief

- **The backend does all the maths.** One tested source of truth; the browser
  only edits input and renders results.
- **Exact values, rounded display.** Numbers are exact rationals inside the
  service, and the display is rounded to 15 significant digits separately. The
  API returns both, and clients send the exact value back, so `1 ÷ 3 × 3` is
  `1` with no rounding hacks. `ln`, `log`, `exp` and powers without an exact
  result are computed from the exact operand in 192-bit arithmetic and keep 34
  digits, so operands very close to 1 (`ln(1 + 1e-20)`) keep their digits. The
  other functions without exact results use `float64` internally.
- **No snapping.** Exact results come from exact algorithms (integer powers,
  perfect roots, integer-valued logarithms, special angles), never from
  "close enough" tolerances.
- **Two calculation endpoints.** Scientific mode sends a whole expression to a
  hand-written parser with documented precedence (`evaluate`). Simple
  mode sends one operation at a time and behaves like a pocket calculator
  (`operations`).
- **No backend dependencies.** Go's standard library covers routing, JSON,
  logging and testing.
- **Resilient currency data.** One upstream call fetches every rate; the
  service caches it for an hour, merges concurrent refreshes, and serves
  clearly marked stale data for up to seven days if the provider fails. Provider
  availability is separate from application health: `GET /health` never calls the
  provider.
- **One deployable.** In production the Go service also serves the built UI,
  which removes the need for CORS.
- **Independent modules.** Shared foundation, per-mode folders, a mode registry
  and shared contract fixtures keep the modes decoupled.
- **Bounded inputs.** Length, depth, exponent, size and body limits mean no
  request can exhaust the server.

Every decision with its alternatives is in the
[decision log](ARCHITECTURE.md#10-decision-log).

## Known limitations

- `ln`, `log`, `exp` and non-exact powers keep 34 significant digits. The
  other irrational results (`sqrt`, `cbrt`, trigonometry, hyperbolics and the
  inverse functions) carry about 16 to 17 digits, so a small residual can show
  after cancellation (for example `sqrt(2)^2 - 2` is about `1.4e-16`, and
  `sqrt(1 + 1e-20) - 1` is `0` although the true value is about `5e-21`).
- A literal or result closer to 1 than about `1e-154` does not survive the
  512-bit guard: `1 + 1e-200` is rounded to 34 digits, which is `1`.
- In radian mode `sin(pi)` is `0`, `cos(pi/2)` is `0` and `tan(pi/2)` is a
  domain error. This works because the evaluator tracks exact multiples of
  `pi` through sums, products with plain numbers, ratios and identity
  operations (`pi + 0`, `pi * 1`, `pi ^ 1`, `abs(-pi)`), not by rounding tiny
  results to zero. The tag does not survive `ans` (results travel as plain
  fractions) or an operation that cannot keep it, so `sin(ans)` after `pi` and
  `sin(pi^2/pi)` give about `-1.2e-34` or a similar residual, the true sine of
  the stored approximation.
- Exact values are guarded at 512 bits per numerator or denominator; larger
  ones are rounded to 34 significant digits. So `100!/98!` displays `9900`
  but is not carried as exactly `9900`. Integer powers up to 1000 are exact
  while the result stays under about 60000 bits; larger exponents are computed
  in 192-bit arithmetic and keep 34 digits.
- `√` and `∛` are function names and need parentheses (`√(9)`, not `√9`).
- Accessibility was checked with axe-core, the browser accessibility tree and
  keyboard runs. It has not been tried with a real screen reader. Touch
  behaviour was checked on one physical Android phone and in browser
  emulation; no iOS device or Safari was tested. This is not a claim of full
  accessibility conformance.
- Currency mode: exchange rates are the European Central Bank's daily reference
  rates for about 30 currencies, published once per working day. They are not
  real-time or tradable quotes, and over a weekend the rate date is the previous
  working day.
- Currency mode: a result is rounded to the currency's minor units, so an amount
  worth less than one minor unit shows as `0.00` or `0.01`; the unit rate to 6
  significant digits carries the precision.
- Currency mode: the rate cache lives in one process, so several instances would
  each keep their own.
- No authentication or rate limiting; add both before any public deployment.
- English only, with `.` as the decimal separator.

## Documentation

| Document | Contents |
|---|---|
| [PRD.md](PRD.md) | Objectives, scope, requirements, UX, edge cases, acceptance criteria |
| [ARCHITECTURE.md](ARCHITECTURE.md) | Components, data flow, API contract, extension points, testing, deployment, decision log |
