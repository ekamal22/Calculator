# Architecture

| | |
|---|---|
| Document status | All three modes implemented and integrated; automated verification passed; acceptance pending |
| Date | 2026-12-17 |
| Related documents | [README.md](README.md), [PRD.md](PRD.md) |

This document describes how the calculator is built and why. Requirement IDs
such as `S-5` or `P-3` refer to the [PRD](PRD.md). Components are marked with
their milestone: **M1** shared foundation and Scientific mode, **M2** Simple
mode, **M3** Currency mode and final integration. [Section 12](#12-implementation-status)
states what exists at the current point in the history.

## 1. Overview

The system is a single-page React application and a stateless Go HTTP service.
The browser never computes or rounds a number: it edits input, calls the
service and renders the answer. The only external dependency is a public
exchange-rate API, reached from the Go service and never from the browser.

```mermaid
flowchart LR
    subgraph Browser
        UI["React SPA<br/>Simple | Scientific | Currency"]
    end
    subgraph "Go service (one process)"
        API["httpapi<br/>routing, validation, error mapping"]
        CALC["calc<br/>exact numbers, math functions"]
        EXPR["expr<br/>lexer, parser, evaluator"]
        CUR["currency<br/>rate cache and conversion"]
        ERR["apperr<br/>coded errors"]
        STATIC["static file server<br/>(built SPA)"]
    end
    FX[("Frankfurter API<br/>ECB reference rates")]

    UI -->|"JSON over HTTP /api/v1"| API
    UI -.->|"loads app"| STATIC
    API --> CALC
    API --> EXPR
    API --> CUR
    EXPR --> CALC
    CUR --> CALC
    CALC --> ERR
    EXPR --> ERR
    CUR --> ERR
    CUR -->|"HTTPS, cached"| FX
```

### 1.1 Data flow: calculation

```mermaid
sequenceDiagram
    participant U as User
    participant F as Frontend mode
    participant A as httpapi
    participant D as calc or expr
    U->>F: key press or Enter
    F->>A: POST /api/v1/evaluate or /operations
    A->>A: decode strictly, validate, bound sizes
    A->>D: Evaluate or Apply
    D-->>A: exact Number, or coded error
    A-->>F: 200 {result, exact}, or error envelope
    F-->>U: render result, remember exact for the next call
```

The client keeps the `exact` value of the latest result and sends it back
(as an operand, or as `ans`) when the user continues from that result. The
displayed string is for people only.

### 1.2 Data flow: currency conversion (M3)

```mermaid
sequenceDiagram
    participant F as Currency mode
    participant A as httpapi
    participant S as currency service
    participant C as rate cache
    participant P as provider
    F->>A: POST /api/v1/convert
    A->>S: Convert(amount, from, to)
    S->>C: Rates(ctx)
    alt cache fresh
        C-->>S: snapshot, stale=false
    else cache expired and no refresh running
        C->>P: fetch latest (own timeout)
        P-->>C: snapshot or error
        C-->>S: new snapshot, or last good with stale=true, or error
    else refresh already running
        C-->>S: wait for the same refresh
    end
    S-->>A: Conversion
    A-->>F: 200 JSON or 503 RATES_UNAVAILABLE
```

## 2. Design principles

1. **Correctness before features.** Decimal arithmetic is exact where
   mathematics allows, and the precision policy is explicit and tested.
2. **Internal precision is not display precision.** The backend keeps exact
   values and derives a rounded display string. Rounded text is never fed back
   into a calculation.
3. **Thin edges, rich core.** HTTP and React code translate and present;
   behaviour lives in small, pure, well-tested packages and modules.
4. **One-way dependencies, enforced.** Domain packages know nothing about HTTP
   or JSON. Modes know nothing about each other. Tests and lint rules fail the
   build when these rules are broken.
5. **Modules plug in.** A mode or endpoint is added through documented
   registration points, not by editing its neighbours.
6. **Inject what varies.** Clock, rate provider and API clients are interfaces
   supplied by the caller, so tests are deterministic and offline.
7. **Bound everything.** Every input that could grow has an explicit limit.
8. **Stdlib first.** The backend has no third-party dependencies. The frontend
   keeps runtime dependencies to React.
9. **Documents are part of the code.** They change in the same commit as the
   behaviour they describe.

## 3. Repository layout

Items are labelled with the milestone that introduces them.

```
Calculator/
├── README.md  ARCHITECTURE.md  PRD.md                                  M1
├── Dockerfile  .dockerignore  .gitignore                               M1
├── contract/                    request/response fixtures shared by both sides
│   ├── health.json  evaluate.json                                      M1
│   ├── operations.json                                                 M2
│   └── currencies.json  convert.json                                   M3
├── .github/workflows/ci.yml      continuous integration                M3
├── tests/verification/          HTTP, outage and browser checks        M3
├── backend/
│   ├── go.mod                   module github.com/ekamal22/Calculator/backend
│   ├── cmd/server/
│   │   ├── main.go              flags, signals, graceful shutdown      M1
│   │   └── features.go          ordered list of API features           M1, M2, M3
│   └── internal/
│       ├── apperr/              coded error type shared by all packages  M1
│       ├── architecture/        dependency-rule test                     M1
│       ├── config/              core environment settings                M1
│       ├── calc/                numbers, formatting, math functions      M1
│       │   ├── apply.go         named operations (operations endpoint)   M2
│       │   └── decimal.go       fixed-place and significant rounding     M3
│       ├── expr/                lexer, parser (AST), evaluator           M1
│       ├── currency/            provider, cache, conversion, own config  M3
│       │                        (owns its error codes; rounding helpers in calc/decimal.go)
│       └── httpapi/
│           ├── server.go router.go middleware.go json.go errors.go static.go   M1
│           ├── evaluate.go health.go                                           M1
│           ├── operations.go                                                   M2
│           └── currency.go                                                     M3
└── frontend/
    ├── package.json  vite.config.ts  tsconfig.json  eslint.config.js   M1
    └── src/
        ├── main.tsx  App.tsx                                           M1
        ├── api/
        │   ├── http.ts          fetch wrapper, ApiError, abort/timeout  M1
        │   ├── types.ts         shared wire types (NumericResult, ...)  M1
        │   ├── services.ts      ApiServices composition + React context M1, M2, M3
        │   ├── scientific.ts                                            M1
        │   ├── operations.ts                                            M2
        │   └── currency.ts                                              M3
        ├── components/          ModeTabs, CalculatorShell, Display, Key, Keypad,
        │                        ErrorMessage, LiveRegion, ToolButton    M1
        ├── lib/                 display helpers, storage wrapper, keyboard hook   M1
        ├── styles/              tokens.css, global.css                  M1
        ├── test/                render helper, fetch fake, a11y helpers M1
        └── modes/
            ├── registry.ts      ordered list of modes                   M1, M2, M3
            ├── scientific/                                              M1
            ├── simple/                                                  M2
            └── currency/                                                M3
```

`internal/` keeps the packages private to the module. A `pkg/` directory is
deliberately absent: nothing is meant for reuse outside this service.

## 4. Backend

### 4.1 Package responsibilities

| Package | Responsibility | May import |
|---|---|---|
| `apperr` | The `Error` type: a stable `Code`, a user-safe `Message`, a `Kind` (invalid input, unprocessable, unavailable, plus the HTTP-level kinds of section 4.6) and an optional `Position`. | stdlib |
| `calc` | The `Number` type, parsing, display formatting, exact token, the arithmetic primitives, math functions (powers, roots, logarithms, trigonometry, factorial), the precision policy. No I/O. | `apperr` |
| `expr` | Turn an expression string into an AST and evaluate it using `calc`. Reports syntax errors with positions. | `calc`, `apperr` |
| `currency` (M3) | `Provider` interface and the Frankfurter implementation, the snapshot cache with TTL, stale fallback and coalesced refresh, cross-rate conversion, its own configuration loader. | `calc`, `apperr` |
| `httpapi` | Router, middleware, strict JSON decoding, error mapping, static serving, and one file per endpoint group. Defines small consumer-side interfaces for what each handler needs. | `apperr`, `calc`, `expr`, `currency` |
| `config` | Core environment settings (listen port, static directory, logging, shutdown) with defaults and validation. | stdlib |
| `cmd/server` | Builds the object graph, lists the features, starts the server, handles signals. | all |

`expr` and `currency` never import each other. The rules are asserted by
`internal/architecture` (section 7.4).

### 4.2 Numeric model (`calc`)

**Terms**

- **Value**: the number the engine works with. It is an exact rational, held in
  a `*big.Rat` inside `calc.Number`.
- **Display**: the string shown to people, derived from a value by rounding to
  15 significant digits. It is never parsed back into a value.
- **Exact token**: the wire form of a value, `n` or `n/d` in lowest terms
  (for example `3`, `-1/3`). Parsing a token returns the identical value.

Every calculation response carries both (`result` is the display, `exact` is
the token). Every number the API accepts may be a decimal or an exact token.
This is what keeps the service stateless and the backend authoritative while
making precision survive across calls:

```
1 / 3      ->  result "0.333333333333333"   exact "1/3"
exact * 3  ->  operands ["1/3", "3"]        result "1"   exact "1"
```

The client holds the token and passes it back; it never interprets it. The
displayed `0.333333333333333` is never used in the second step, so nothing is
rounded between the steps and no result is snapped or special-cased. The same
mechanism serves Scientific mode: the `ans` field of an evaluate request is an
exact token (requirement P-3).

**Exactness classes**

| Class | Operations | Representation |
|---|---|---|
| Exact | `+ - * /`, negation, percent, integer powers (exponent magnitude up to 1000), rational powers whose root is exact (`8^(1/3) = 2`), square and cube roots of perfect rational squares and cubes, integer-valued logarithms (`log(1000) = 3`, `log(8, 2) = 3`), factorials, and degree-mode trigonometry at special angles | The exact rational |
| High precision | `ln`, `log` and `exp` without an exact result, and powers without an exact result (`2^0.5`, `(1 + 1e-20)^1e20`) | Computed from the exact operand in 192-bit arithmetic, rounded to 34 significant digits, taken as an exact rational |
| Approximate | Every other function result (`sqrt(2)`, `sin(1)`, `cbrt`, hyperbolics, the inverse trigonometric functions) | The nearest `float64`, converted to its shortest round-trip decimal (at most 17 significant digits), taken as an exact rational |

How the exact classes are computed (none of this inspects the final answer):

- **Integer powers** use repeated squaring on rationals. A `float64` pre-check
  rejects results outside the supported range before any big-number work.
- **Rational powers** `x^(a/b)` with denominator `b` up to 64 and `|a|` up to
  1000 take the `b`-th root of the numerator and denominator with integer
  Newton iteration. If both roots are exact the result is exact; otherwise the
  value falls to the approximate path. A negative base needs an odd
  denominator (a real root exists) and gives `DOMAIN_ERROR` otherwise.
- **Roots**: `sqrt` and `cbrt` use the same exact integer root with indices 2
  and 3.
- **Logarithms** compute `ln(x) / ln(base)` (see "Logarithm, exponential and
  power" below) to obtain a candidate integer `k`, then verify `base^k = x` in
  exact rational arithmetic. If it holds the result is exactly `k`; otherwise
  the 34-digit quotient is used. The same procedure serves `log`, `log2` and
  `log(x, base)`.
- **Degree-mode trigonometry** reduces the angle modulo 360 in exact rational
  arithmetic. Where a table of special angles gives a rational result (`sin`
  and `cos` at multiples of 30 degrees, `tan` at multiples of 45 degrees, and
  `asin`, `acos`, `atan` at the matching rational inputs) the exact value is
  returned. `tan` at 90 and 270 degrees is `DOMAIN_ERROR`. Other angles are
  reduced as described under "Trigonometry and `pi`" below and evaluated with
  `math`.
- **Factorial** is exact via `big.Int` for integers 0 to 170.

**Logarithm, exponential and power (as built).** Converting an exact operand to
`float64` rounds `1 + 1e-20` to exactly `1`, and every digit that decides
`ln(1 + 1e-20) = 1e-20` or `(1 + 1e-20)^1e20 = e` is gone before the function
runs. `ln`, `log`, `exp` and every power without an exact form therefore work
from the exact rational operand (`calc/bigmath.go`), never from its `float64`
image:

- `ln x` writes `x = m * 2^k` with `3/4 <= m <= 3/2` and sums the series
  `ln m = 2 * atanh(z)`, `z = (m - 1) / (m + 1)`. `z` is formed as an exact
  rational and only then converted to a 192-bit float, so it keeps full relative
  precision however close `m` is to 1. No subtraction of nearly equal floats
  occurs anywhere.
- `exp y` writes `y = k * ln 2 + r`, sums the Taylor series of `exp(r / 256)` and
  squares eight times.
- `x^y` is `exp(y * ln x)` in the same arithmetic. The product `y * ln x` is
  formed in 192 bits, so a huge exponent does not multiply a rounding error.
- The result is rounded to 34 significant digits (not the 17 of a `float64`),
  so `log(1000.0000000000001, 10)` is `3.00000000000000004...` and never the
  integer `3`. Only `exp` arguments above about 709 or below about -709 are
  `OUT_OF_RANGE`.
- `asin` and `acos` evaluate `atan2(x, sqrt((1 - x)(1 + x)))` with the factors
  formed exactly, so `acos(1 - 1e-20)` is about `1.41e-10` rather than `0`.

The cost is about 10 to 15 microseconds per call (`go test -bench Numerics`).
Nothing is snapped: the same exact-verification rule as before decides whether a
logarithm is an integer.

**Trigonometry and `pi` (as built).** Every trigonometric function reduces its
angle as `angle = 90 degrees * quadrant + r` with `|r| <= 45 degrees`, and only
three kinds of remainder have exact results: `sin r` at `0` and `+-30 degrees`
(`0`, `+-1/2`), `cos r` at `0` (`1`) and `tan r` at `0` and `+-45 degrees`
(`0`, `+-1`). `tan` is undefined exactly when `r = 0` in an odd quadrant. The
reduction is exact rational arithmetic for degrees and for angles that are
rational multiples of `pi`. For a plain radian value it uses `pi` held to 1700
bits (Machin's formula, computed once), so an angle close to a multiple of `pi`
keeps its true tiny sine instead of losing it to a coarse `pi`. Nothing is
rounded to zero anywhere.

The only way `sin(pi) = 0` arises is therefore mathematical, not numerical: the
evaluator carries a value as either a plain rational or an exact multiple
`q * pi` (a tagged coefficient `q`). Sums of multiples, a multiple times or
divided by a plain number, the ratio of two multiples (which is plain),
unary minus, `%`, `abs` and the identity operations (`+ 0`, `- 0`, `0 +`,
`0 -`, `* 1`, `/ 1`, `^ 1`) keep or derive the tag; every other operation drops
it.
A radian `sin`, `cos` or `tan` of a tagged value is reduced exactly, and the
inverse functions return exact results at `0`, `+-1/2` and `+-1` as multiples
of `pi`. This is not a symbolic engine: it models `Q * pi` and nothing else.
Two consequences are documented limitations (section 11): results and `ans`
travel as plain rationals, so `sin(ans)` after `pi` gives the sine of the
34-digit approximation, and an operation that is not an identity (for example
`pi^2/pi`) drops the tag.

**Precision policy**

1. **Internal.** Values are exact rationals (above). Constants `pi` and `e` are
   held at 34 significant digits.
2. **Guard.** If a numerator or denominator exceeds 512 bits, the value is
   rounded to 34 significant digits. This bounds CPU, memory and token size for
   pathological inputs without affecting realistic ones. Operands parsed from
   requests go through the same guard.
3. **Display.** The display string has at most 15 significant digits, rounded
   half away from zero. It is plain decimal when the decimal exponent is
   between -7 and 20 inclusive, with trailing zeros removed, and
   JavaScript-style scientific notation otherwise (`1.5e+30`, `1e-8`).
   Negative zero never appears. Formatting is locale-independent.
4. **Range.** Nonzero magnitudes outside `[1e-308, 1e308)` raise
   `OUT_OF_RANGE`. This mirrors the `float64` range so every function behaves
   consistently.
5. **No snapping.** There is no tolerance-based rounding, no "close enough to
   an integer" test and no special case for any expression. Exactness comes
   from exact algorithms, and the only roundings are the three above and the
   numerical steps (the `float64` bridge and the 34-digit rounding of `ln`,
   `log`, `exp` and powers).

Consequences worth knowing: `sqrt(2)^2` displays `2` because 15-digit display
rounding hides the 17-digit internal difference, while `sqrt(2)^2 - 2` shows the
true residual (`1.44810692353644e-16`). `1/3 - 0.333333333333333` shows
`3.33333333333333e-16`, because the two numbers genuinely differ.

**Operand parsing.** Accepted forms are a decimal
`[+-]?(\d+(\.\d*)?|\.\d+)([eE][+-]?\d+)?` or a fraction `[+-]?\d+/\d+`
with a nonzero denominator. The string is limited to 400 characters and a
decimal exponent to 400 in magnitude before it reaches `big.Rat`, so
`1e999999999` can never allocate. `NaN`, `Infinity`, hex, underscores and
surrounding spaces are rejected with `INVALID_OPERAND`.

### 4.3 Named operations (`calc/apply.go`, M2)

The primitives (`Add`, `Sub`, `Mul`, `Div`, `Pow`, `Sqrt`, `Neg`) belong to
the M1 foundation because the expression evaluator uses them. M2 adds the
`Apply` dispatcher that the `operations` endpoint calls. It validates the
operation and operand count before parsing exact numbers:

| Operation | Operands | Rule |
|---|---|---|
| `add`, `subtract`, `multiply` | 2 | Exact. |
| `divide` | 2 | Exact; divisor zero is `DIVISION_BY_ZERO`. |
| `power` | 2 | The `^` rules above. |
| `sqrt` | 1 | Negative is `DOMAIN_ERROR`. |
| `negate` | 1 | Exact; used for the sign toggle on computed results. |
| `percent` | 1 or 2 | One operand `x` gives `x / 100`. Two operands `[base, x]` give `base * x / 100`. |

The two-operand `percent` lets the Simple-mode frontend implement the
conventional "b percent of a" rule (S-5) with one call and no arithmetic in the
browser. It uses a single rational calculation before the precision guard,
avoiding intermediate rounding and overflow. Square and reciprocal use
`power` with exponent `2` and `divide` with numerator `1` respectively.

### 4.4 Expression engine (`expr`, M1)

A hand-written tokenizer and recursive-descent parser produce an AST that a
separate evaluator walks. Separating the stages lets tests assert parse
structure independently of numeric results.

**Grammar** (EBNF, lowest precedence first):

```
expression     = additive ;
additive       = multiplicative { ("+" | "-" | "−") multiplicative } ;
multiplicative = unary { ("*" | "×" | "/" | "÷") unary | implicit } ;
implicit       = power ;       (* only where a number, a name or "(" follows a complete operand *)
unary          = ("+" | "-" | "−") unary | power ;
power          = postfix [ "^" unary ] ;  (* right associative; exponent may be signed *)
postfix        = primary { "!" | "%" } ;
primary        = number | constant | call | "(" expression ")" ;
call           = identifier "(" [ expression { "," expression } ] ")" ;
constant       = "pi" | "π" | "e" | "ans" ;
number         = digits [ "." digits ] [ exponent ] | "." digits [ exponent ] ;
exponent       = ("e" | "E") [ "+" | "-" ] digits ;
```

Notes on the grammar:

- `power = postfix [ "^" unary ]` makes `^` right associative and binds tighter
  than unary minus on its left (`-2^2 = -4`) while allowing a signed exponent
  (`2^-1`).
- A sign is unary exactly where an operand is expected (at the start, after an
  operator, after `(` or `,`) and binary exactly after a complete operand.
  Implicit multiplication never begins at a sign, so `2 -3` is a subtraction
  while `2(-3)` is a product. This is the one rule that separates binary
  `+ -`, unary signs and implicit multiplication.
- Implicit multiplication applies when a number, a name or `(` directly follows
  a complete operand (a primary, a closing parenthesis, a factorial or a
  percent): `2(3+4)`, `2pi`, `3!2`. It has the same precedence and
  associativity as `*`, so `1/2(3)` is `(1/2)*3`. Two adjacent number
  literals (`2 3`, `1.2.3`) are a `SYNTAX_ERROR`; `**` is a `SYNTAX_ERROR`.
- A number followed directly by `e` and an optional sign and digits is
  exponent notation (`2e3 = 2000`, `2e-3 = 0.002`). With a space (`2 e-3`) or
  without digits (`2e`) the `e` is the constant, so `2 e-3` is `2 * e - 3`.
- A function name without `(` is a `SYNTAX_ERROR`; names are matched
  case-insensitively. The notation the keypad shows is an alias layer in the
  lexer and one table in the parser (`symbolNames`): `π` is `pi`, `√` is
  `sqrt`, `∛` is `cbrt`, and `sin⁻¹`, `cos⁻¹`, `tan⁻¹` are `asin`, `acos`,
  `atan`. `√` and `∛` are ordinary function names, so `√9` is a
  `SYNTAX_ERROR` (`Expected '('`). The aliases are single code points or fixed
  suffixes, so error positions count the same in either notation.
- Unary minus sits below `^` and above `*`, so `-2^2 = -4` and `2*-3 = -6`.
- `%` is a pure postfix `/ 100`. It never inspects the left operand; the
  context-sensitive percent of Simple mode is an operation, not syntax.
- `ans` is the previous result supplied by the request (an exact token), `0`
  when absent.

**Functions** (name: arity). Names are case-insensitive. An unknown name is
`UNKNOWN_IDENTIFIER` with its position; a wrong argument count is
`SYNTAX_ERROR` at the function name.

| Function | Arity | Domain and notes |
|---|---|---|
| `sqrt`, `cbrt`, `abs`, `exp` | 1 | `sqrt` needs `x >= 0`; `cbrt` accepts negatives |
| `ln` | 1 | `x > 0` |
| `log` | 1 or 2 | `log(x)` is base 10; `log(x, base)` is the logarithm of `x` in `base`; needs `x > 0`, `base > 0`, `base != 1` |
| `log2` | 1 | `x > 0` |
| `sin`, `cos`, `tan`, `asin`, `acos`, `atan` | 1 | Angle unit applies; `asin` and `acos` need `-1 <= x <= 1` |
| `sinh`, `cosh`, `tanh` | 1 | Hyperbolic functions ignore the angle unit |

`log(x, base)` takes the argument first, as spreadsheets and most programming
languages do, and its labelled key inserts `log(` so the user continues with
`x, base)`.

**Errors.** Syntax errors carry a zero-based position counted in Unicode code
points, and a human-readable message. Evaluation errors carry one too, at the
operator or function that failed (for example `1/0` points at the `/`), and
the arity of a call is checked in the parser with the position at the function
name. The parser tracks nesting depth and
rejects more than 64 levels. Expressions longer than 512 characters are
rejected before tokenizing. A fuzz test asserts that no input panics or hangs.

**Evaluation.** The evaluator is a type switch over AST nodes. Function calls
delegate to `calc`. Intermediate values stay exact subject to the guard, so
`1/3*3` is exactly `1` inside a single expression. The angle unit and `ans` are
evaluation context passed in, never global state.

### 4.5 Currency subsystem (`currency`, M3)

**Provider.** A small interface isolates the data source:

```go
type Provider interface {
    Fetch(ctx context.Context) (Snapshot, error)
}
```

`Snapshot` holds the base currency, the publication date, the rate table as
exact rationals, the currency names and the time it was fetched. The
`Frankfurter` implementation calls `GET {base}/v1/latest` (base currency EUR,
all symbols) and `GET {base}/v1/currencies`, decodes numbers with
`json.Decoder.UseNumber` so decimal text is never routed through `float64`, and
validates the payload (non-empty rates, positive finite values, parsable date).
A failed or empty names call is non-fatal: codes are used as names. The
supported currencies are exactly those the provider returns, about 30.

**Why one table.** The provider's default base is EUR and one call returns every
rate. The service converts any pair via cross rates, `rate(from -> to) =
rates[to] / rates[from]` with `rates[EUR] = 1`. One upstream call therefore
serves all pairs, and the cache has exactly one entry.

**Cache policy.**

| Parameter | Default | Meaning |
|---|---|---|
| TTL | 1 hour | A snapshot younger than this is fresh. The provider publishes once per working day, so shorter TTLs add load without freshness. |
| Max stale | 7 days | If a refresh fails, the last good snapshot is served with `stale: true` while it is younger than this. Beyond it the service returns `RATES_UNAVAILABLE`. Ages are measured from the service's own fetch time, not from the rate date. |
| Upstream timeout | 5 seconds | Per provider call. |
| Failure back-off | 30 seconds (`RATES_BACKOFF`) | After a failed refresh no new attempt is made for this long, so an outage is not hammered. During back-off the stale snapshot is served directly. Configurable so outage and recovery can be exercised in seconds. |

**Two dates.** A snapshot carries the date the ECB published its reference rates
(`rateDate`, from the provider) and the instant this service retrieved them
(`fetchedAt`, from the service clock). They are different facts. The rates are
published once per working day, so `rateDate` can be several days older than
`fetchedAt` over a weekend or holiday and the snapshot is still fresh; `stale`
means only that the service could not refresh a snapshot older than the TTL. The
UI shows both, labelled, and never describes the rates as live or real-time.

**Provider availability is not application health.** `GET /health` never calls
the provider, so a container with an unreachable provider is healthy while
`convert` answers `503 RATES_UNAVAILABLE`. Outage tests therefore point
`RATES_BASE_URL` at an unreachable address instead of cutting the container off
the network, which would also cut off the published host port.

**Refresh and concurrency.** Refresh is lazy (on demand) and coalesced. Under a
mutex, the cache either returns a fresh snapshot, joins an in-flight refresh by
waiting on its completion channel, or starts one. The refresh runs under its
own context with the upstream timeout, not the caller's, so one client
disconnecting cannot fail the refresh for the others. Waiters still honour
their own request context. A background warm-up fetch at startup makes the
first user request fast; its failure is logged and ignored. The feature starts it
through the optional `httpapi.Starter` interface (section 4.6), which `main` calls
once the server is listening.

**Conversion.** Codes are trimmed and upper-cased. A value that is not three
ASCII letters, or a code the snapshot does not list, is `UNSUPPORTED_CURRENCY`.

The **amount policy** is one rule, enforced identically by the service and by the
form (decision D44). Surrounding ASCII spaces and tabs are removed first. What
remains must match `^\d{1,15}(\.\d{0,6})?$` or `^\.\d{1,6}$`: 1 to 15 integer
digits with an optional decimal point and up to 6 decimals (`250`, `250.`,
`12.5`), or a decimal point followed by 1 to 6 digits (`.5`). A sign, an
exponent, thousands separators, a fraction token, `.` alone, an empty string and
spaces inside the number are `INVALID_AMOUNT` in the service; the form shows the
same message and sends nothing, except that an empty field is simply idle. The
response echoes the amount as validated (trimmed).

`result = amount * rate` is computed exactly with `calc`, then rounded once, half
away from zero, to the target currency's minor units (2 digits, 0 for JPY, KRW and
ISK, 3 for the few three-digit ISO 4217 currencies). Rounding once from the exact
value avoids the double rounding that a six-decimal result followed by a second
rounding in the browser would cause, and keeps all rounding in the service
(decision D43). `rate` is the unit rate to 6 significant digits. The two rounding
helpers are new additive functions in `calc/decimal.go`; no existing `calc`
function or output changes, so Scientific and Simple behaviour is untouched. The
browser only inserts thousands separators into the strings it receives.

**Configuration.** The package owns its settings (`RATES_*` below) and loads
them with its own `LoadConfig`, so adding Currency changes no shared
configuration code.

### 4.6 HTTP layer (`httpapi`)

**Router and features.** Paths use Go's `net/http.ServeMux`. A `Router`
wrapper prefixes `/api/v1` and checks the method, so a wrong method returns the
JSON error envelope with an `Allow` header, not the standard library's
plain-text 405. Unknown paths under `/api/` return a JSON 404. Everything else
goes to the static file server when configured.

An endpoint group is a `Feature`:

```go
type Feature interface {
    Register(r *Router)
}
```

`cmd/server/features.go` returns the ordered list of features and an error:
`features(env)` receives the process environment and the logger, so a feature that
loads its own settings (Currency) can refuse to start with a clear message.
Registration lines are kept apart by blank lines so two features added in parallel
merge cleanly. Each feature lives in its own file with its own tests and
consumer-side interfaces. `health` is part of the core and always registered.

A feature that needs work after the server is listening (Currency warms its rate
cache) implements the optional `Starter` interface, `Start(ctx)`, and `main`
calls it in a goroutine (M3).

**Error mapping.** Handlers return `*apperr.Error` values. `httpapi` maps the
error `Kind` to a status once, centrally, so a new feature adds error codes
without touching the mapping:

| Kind | Status | Meaning |
|---|---|---|
| invalid input | 400 | The request cannot be understood as the endpoint's schema |
| unprocessable | 422 | A well-formed request that cannot be computed |
| unavailable | 503 | Required upstream data is unavailable |
| not found | 404 | Unknown API path |
| method not allowed | 405 | Wrong HTTP method (the `Allow` header lists the right ones) |
| unsupported media | 415 | Content type is not `application/json` |
| payload too large | 413 | Body over 16 KiB |
| internal | 500 | Unexpected failure, logged, never exposed |

The 400 versus 422 rule is intentional: 400 means "I could not read your
request", 422 means "I read it and it cannot be computed". HTTP-level problems
use their own statuses (404, 405, 413, 415); unexpected failures are 500
`INTERNAL`, logged with the request ID and never exposed.

**Middleware** (outermost first, as built): request ID (accepts an incoming
`X-Request-ID` matching `^[A-Za-z0-9._-]{1,64}$`, else generates 16 hex digits,
and echoes it in the response), structured access log (method, path, status,
duration, request ID; never bodies or query strings), security headers, panic
recovery. The body size limit is applied by the strict decoder
(`http.MaxBytesReader`, 16 KiB). Recovery sits inside the access log, not
outside it as first drafted, so a recovered panic is logged with its real 500
status and request ID instead of escaping the log.

**Strict decoding.** Handlers accept only `Content-Type: application/json`,
read at most 16 KiB, reject unknown fields and trailing data, and decode
numeric fields as text so decimal strings are preserved.

**Static serving.** When `STATIC_DIR` is set, files are served from it with a
fallback to `index.html` for unknown non-`/api` paths. Hashed assets under
`/assets/` get `Cache-Control: public, max-age=31536000, immutable`;
`index.html` gets `no-cache`. Every response, API and static, carries
`X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer` and a
`Content-Security-Policy` of `default-src 'self'; img-src 'self' data:;
base-uri 'none'; frame-ancestors 'none'`. The built app runs under this policy
without violations.

### 4.7 Configuration

Core settings (`config`, M1):

| Variable | Default | Purpose |
|---|---|---|
| `PORT` | `8080` | Listen port |
| `STATIC_DIR` | empty (disabled) | Directory with the built SPA |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn`, `error` |
| `LOG_FORMAT` | `text` | `text` or `json` |
| `SHUTDOWN_TIMEOUT` | `10s` | Grace period on SIGINT or SIGTERM |

Currency settings (`currency.LoadConfig`, M3):

| Variable | Default | Purpose |
|---|---|---|
| `RATES_BASE_URL` | `https://api.frankfurter.dev` | Provider base URL (overridable for tests and mirrors) |
| `RATES_TTL` | `1h` | Fresh duration |
| `RATES_MAX_STALE` | `168h` | Maximum age of a stale snapshot |
| `RATES_TIMEOUT` | `5s` | Upstream call timeout |
| `RATES_BACKOFF` | `30s` | Pause after a failed refresh |

Invalid values stop the process at startup with a clear message. No secrets
exist: the provider needs no key.

### 4.8 Server lifecycle

`http.Server` runs with `ReadHeaderTimeout` 5 s, `ReadTimeout` 10 s,
`WriteTimeout` 15 s and `IdleTimeout` 60 s. `main` listens for SIGINT and
SIGTERM, then calls `Shutdown` within `SHUTDOWN_TIMEOUT`. A `-healthcheck` flag
makes the binary perform a local `GET /api/v1/health` and exit 0 or 1, which
lets a minimal container image provide a health check without a shell.

## 5. Frontend

### 5.1 Stack

React with TypeScript in strict mode, built by Vite. Vitest with React Testing
Library and user-event for tests. ESLint with typescript-eslint, and Prettier
formatting. Styling is plain CSS: shared design tokens as custom properties plus
CSS Modules per component, with no UI framework. Runtime dependencies are
`react` and `react-dom` only. Exact versions are pinned by `package-lock.json`.

### 5.2 Shared foundation (M1)

| Piece | Responsibility |
|---|---|
| `App` | Owns the active mode, read from and written to `location.hash` with a `hashchange` listener (G-1). Looks modes up in the registry. An unknown hash selects the first registered mode. Modes are loaded on first visit and then kept mounted but hidden, so in-session state survives switching (G-8). |
| `modes/registry.ts` | An ordered array of `{ id, label, load }` entries. `load` is a lazy `import()`, so each mode is a separate chunk. The tab bar is generated from it, so only implemented modes appear, and it is shown only once there is more than one (with Scientific alone, the panel stands by itself). Order is Simple, Scientific, Currency. |
| `api/http.ts` | A small `fetch` wrapper: JSON in and out, 10 s timeout, `AbortSignal` support. Maps every failure to one `ApiError` shape (`code`, `message`, `status`, optional `position`), with `NETWORK_ERROR` and `TIMEOUT` as client-side codes. |
| `api/types.ts` | Shared wire types, notably `NumericResult { result: string; exact: string }`. |
| `api/services.ts` | `ApiServices`, an object with one member per feature (`scientific`, later `operations` and `currency`), a React context and a `useServices()` hook. Each feature API is an interface in its own file plus a `fetch`-based implementation. Components depend on the interface, so tests inject fakes. |
| `components/` | Presentational pieces with no API knowledge: `ModeTabs` (WAI-ARIA tablist with roving focus), `CalculatorShell` (the common card, responsive frame and footer slot), `Display`, `Key` (variants: digit, operator, function, accent), `Keypad` (CSS grid with row and column spans), `ErrorMessage` (`role="alert"`), `LiveRegion`, `ToolButton` (a compact toggle for option rows, with `aria-pressed` or `aria-expanded`). |
| `lib/` | Display helpers (`splitExponent` for strings such as `1.5e+30`, `displaySize`, `typographicMinus`; grouping and `Intl.NumberFormat` for currency results arrive with M3), `createSafeStorage` (tolerates unavailable storage), `useMediaQuery`, and a `useKeyboard` hook for window-level key maps that are active only while a mode is visible. Helpers format strings that came from the API; they never perform arithmetic. |
| `styles/tokens.css` | Design tokens: colour roles for light and dark, spacing scale, radii, type scale, key size, focus ring, motion durations, elevation. The single breakpoint, 480 px, is fixed and documented there because CSS custom properties cannot be used in media queries. |
| `test/` | `setup.ts` (jest-dom, cleanup, a `matchMedia` stub controlled with `setMedia`), `render.tsx` (`renderWithServices(ui, services)`, `fakeServices(overrides)`, `servicesWith(evaluate)`, `response(...)`, `expectNoAxeViolations(container)` backed by axe-core), and `contract.ts` (`loadFixture(name)` reads `contract/*.json`; `contractFetch(fixture, defaults)` is a `fetch` replacement that answers from a fixture; `forState(fixture, state)` selects the cases of one server state). `fakeServices` provides only the features a test names: any other feature is a stand-in that can be read (a mode may destructure it) but throws, naming the method, if called, so adding a feature to `ApiServices` never edits the helper or other modes' tests. |

Every mode component is the default export of its file and receives `ModeProps { active: boolean }`. `active` is false while its tab is hidden; a hidden mode stays mounted but must not react to the keyboard (use `useKeyboard(handler, active)`).

### 5.3 Scientific mode (M1)

`modes/scientific/` contains:

- `expression.ts`: pure functions for caret-aware editing (insert text at a
  selection, backspace, clear) and for mapping an API error position (Unicode
  code points) to a UTF-16 index for the caret.
- `keys.ts`: the key table. Each key has a label, an accessible name (for
  example "natural logarithm"), the text it inserts, a variant and a page (main
  or "More"). The inverse toggle swaps `sin` with `sin⁻¹` and so on. Keys insert
  the notation they are labelled with (`π`, `×`, `÷`, `−`, `√(`, `∛(`, `sin⁻¹(`,
  `Ans`); the frontend sends the field text to the backend unchanged and never
  rewrites typed ASCII, so there is no frontend translation layer and no position
  mapping. `expression.ts` removes a whole function opener (`sin⁻¹(`, `√(`) with one
  backspace. `lib/display.ts` draws a leading hyphen of a result as `−`.
- `reducer.ts`: state (expression, angle unit, inverse toggle, last result with
  its `exact` value, history of up to 20 entries, status) and its transitions.
  Pure and exhaustively tested.
- `HistoryPanel.tsx`: the history list (newest first, restores an expression on
  selection, with a clear button).
- `ScientificMode.tsx` and `useScientific.ts`: the view and the hook that calls
  `services.scientific.evaluate({ expression, angleUnit, ans })` and dispatches
  the outcome.

**Consistency of the angle unit.** A result, an error or a pending request
belongs to the unit it was calculated in. Changing the unit therefore aborts the
in-flight request (as any edit does), returns the status to idle and announces
"Angle unit: radians. Press equals to calculate again". The expression, `ans` (a
plain number, the same in either unit) and the history (every entry records its
own unit) are kept. As a second line of defence the reducer ignores an
`evaluated` action whose `angleUnit` differs from the selected one, so a service
that ignores the abort signal still cannot put a stale answer on screen.
Selecting the unit already in use does nothing and does not cancel a valid
request.

On an error with a position, the field keeps its content, gains
`aria-invalid`, the caret moves to the offending character and the message is
announced. On touch devices (`pointer: coarse`) the field uses `inputmode="none"`
so the keypad is the input, and a keyboard key restores the system keyboard
(X-16).

### 5.4 Simple mode (M2)

`modes/simple/engine.ts` contains two pure functions. `plan(state, key)`
returns the next state and, when a calculation is needed, a request plus its
settlement instructions. `useSimple` performs the request through
`services.operations.apply` and passes the outcome to `settle(plan, outcome)`.
A FIFO queue drains one key at a time, with at most one request in flight.
Unmounting aborts the request; hidden modes ignore global keys but keep state.

An operand is `{ display, exact? }`: a typed entry has only its decimal text;
a computed result also has the backend's `exact` token. Requests use the token
when present (S-13). The state distinguishes entry, waiting for a right operand,
result and error. It keeps a pending binary operation and the last right
operand for repeated equals. Sign toggle edits typed entries locally and calls
`negate` for computed results. Backspace edits only a typed entry, so it never
silently changes a rounded result into an operand. The next digit replaces a
computed result or recovers from an error. CE clears the entry without clearing
the pending operator. C clears all state.

`SimpleMode` uses the shared shell, display, error and keypad components. Its
four-column keypad has a mode-local 28rem maximum card width and the shared
light and dark design tokens. The key map supports ASCII keyboard operators
and calculator symbols; native Enter and Space activate a focused button.
`contract/operations.json` is registered by `operations_test.go` and is reused
by the frontend API and pure engine tests.

### 5.5 Currency mode (M3)

Currency is a form mode (native label, input and select elements), not a keypad
mode. A pure reducer holds the state and a `useConversion` hook performs the
requests; `useCurrencies` loads the currency list once; the last pair is saved
through the storage wrapper. Rules that the reducer and hooks must keep, each with
a regression test:

- **Amount validation** is the policy of section 4.5, mirrored in a pure
  `amount.ts` (a regular expression, no arithmetic). Invalid input shows the
  message under the field and sends nothing; an empty field is idle.
- **A result is never shown under other labels.** The result panel is drawn only
  from the response (its echoed amount, currencies, rate and dates), never from
  the form fields. While a request for different inputs is pending the previous
  result stays visible, marked as updating (`aria-busy`, explicit status text, left out
  of announcements); when the amount becomes invalid, an error arrives or the pair
  is changed to one with no result yet, the panel is cleared.
- **Only the newest request may write.** Each request carries a sequence number.
  The reducer applies an answer only if its number is the current one, so changing
  the inputs from A to B and back to A cannot let the first A overwrite the second
  A (which may carry a newer rate date or stale flag). `AbortController`
  cancellation and a comparison of the echoed inputs remain as further layers.
- **Debounce.** Typing waits 300 ms; a currency change, swap, Enter and Retry send
  immediately.
- **A hidden mode is quiet.** The mode stays mounted when its tab is hidden, but
  it loads the currency list on first activation, and the debounce timer and the
  `online` retry act only while `active` is true. A mode that was never visited is
  never mounted, so it makes no request at all. Showing the tab again does not
  fetch a result that already answers the current inputs; Enter and Retry always
  send.
- **Dates.** The result shows the ECB publication date (`rateDate`) and the
  retrieval time (`fetchedAt`) as separate, labelled facts; the stale notice states
  both.
- **Display.** `format.ts` inserts thousands separators into the strings received
  and never parses, rounds or formats through `Intl`. The result readout is
  mode-local because it presents the amount, result, rate and dates as a
  single labelled group. It wraps long amounts; the shared `Display` now
  wraps long calculator values as well.

### 5.6 Responsive design and accessibility

Mobile-first CSS. Keys use CSS Grid. Below 480 px the calculator fills the
viewport width, the Scientific function keys move onto a second page behind a
"More" key (with a "Back" key to return), and every key keeps at least 44 by 44
CSS pixels. From 480 px upward the calculator is a centred card and Scientific
shows the function and digit panels side by side with every key at once. The
layout is verified at 320, 768 and 1280 px in both colour schemes. The shared
application grids use zero-minimum flexible columns; below 480 px, tabs share
available width with reduced inline padding while preserving the 44 px minimum
target. The integrated Chromium regression checks document width against the
viewport and captures a screenshot and element dimensions on overflow.
The display uses `font-variant-numeric: tabular-nums`, reduces font size for
long values and wraps when needed rather than clipping. At enlarged text
sizes, tabs and keypad labels can wrap while grid tracks stay within the
available width. Empty hidden tab panel containers exist from the first render
so each tab's `aria-controls` resolves, while mode content still loads only
on first visit.

Accessibility is built in, not added: semantic buttons, a tablist with roving
tabindex, an `aria-live="polite"` region for results, `role="alert"` for
errors, visible focus rings, `prefers-color-scheme` and
`prefers-reduced-motion` support, and AA contrast verified for both schemes.
Each mode owns and tests its own keyboard and accessibility requirements.

### 5.7 Development and production wiring

In development, Vite serves the SPA on port 5173 and proxies `/api` to
`http://localhost:8080`, so the browser sees one origin and no CORS
configuration is needed. In production, the Go service serves the built SPA
and the API from the same origin, which is why the backend has no CORS code.

## 6. API contract

Base path `/api/v1`. All bodies are UTF-8 JSON. Every response carries
`X-Request-ID`. Calculation responses are `Cache-Control: no-store`.
Availability by milestone: `health` and `evaluate` (M1), `operations` (M2),
`currencies` and `convert` (M3).

### 6.1 Numbers

| Direction | Form |
|---|---|
| Request | A decimal string (recommended), a JSON number, or an exact fraction string `n/d`. Limits in PRD section 8.1. |
| Response | `result`: display string, at most 15 significant digits. `exact`: exact token, `n` or `n/d` in lowest terms, matching `^-?\d+(/\d+)?$`. |

Clients treat `exact` as opaque and pass it back wherever a number is accepted.
Unless stated otherwise every calculation response contains both fields.

### 6.2 `POST /evaluate` (M1)

Request. `angleUnit` is optional (`degrees` by default, or `radians`). `ans` is
optional and holds the previous result as an exact token or decimal; it
defaults to `0`.

```json
{ "expression": "2 * (3 + 4)^2 - log(1000)", "angleUnit": "degrees", "ans": "1/3" }
```

Response `200`:

```json
{ "expression": "2 * (3 + 4)^2 - log(1000)", "angleUnit": "degrees", "result": "95", "exact": "95" }
```

Errors: `INVALID_REQUEST`, `INVALID_ANGLE_UNIT`, `INVALID_OPERAND` (invalid
`ans`) (400); `SYNTAX_ERROR` and `UNKNOWN_IDENTIFIER` (422, with `position`);
`EXPRESSION_TOO_COMPLEX`, `DIVISION_BY_ZERO`, `DOMAIN_ERROR`, `OUT_OF_RANGE`
(422).

### 6.3 `POST /operations` (M2)

Request:

```json
{ "operation": "divide", "operands": ["1", "3"] }
```

Response `200`:

```json
{ "operation": "divide", "operands": ["1", "3"], "result": "0.333333333333333", "exact": "1/3" }
```

The follow-up call carries the exact value:

```json
{ "operation": "multiply", "operands": ["1/3", "3"] }
```

```json
{ "operation": "multiply", "operands": ["1/3", "3"], "result": "1", "exact": "1" }
```

Operations: `add`, `subtract`, `multiply`, `divide`, `power` (2 operands),
`sqrt`, `negate` (1), `percent` (1 or 2). Errors: `INVALID_REQUEST`,
`UNKNOWN_OPERATION`, `INVALID_OPERAND_COUNT`, `INVALID_OPERAND` (400);
`DIVISION_BY_ZERO`, `DOMAIN_ERROR`, `OUT_OF_RANGE` (422).

### 6.4 `GET /currencies` (M3)

Response `200`:

```json
{
  "currencies": [ { "code": "EUR", "name": "Euro" }, { "code": "USD", "name": "United States Dollar" } ],
  "rateDate": "2026-12-16",
  "stale": false,
  "source": "European Central Bank via Frankfurter"
}
```

The list is sorted by code. `rateDate` is the date the ECB published the rates;
the list is read at runtime and never hard-coded. Errors: `RATES_UNAVAILABLE` (503).

### 6.5 `POST /convert` (M3)

Request:

```json
{ "amount": "250", "from": "usd", "to": "EUR" }
```

Response `200`:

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

`amount` follows the amount policy of section 4.5 and is echoed trimmed, so a
client can match an answer to the inputs it sent. `result` is a decimal string in
the target currency's minor units, rounded once by the service. `rate` is the unit
rate (one `from` in `to`) to 6 significant digits. `rateDate` is the ECB
publication date and `fetchedAt` the time this service last retrieved the rates;
`stale` is true when `fetchedAt` is older than the TTL because a refresh failed.

There is deliberately no `exact` field. `exact` exists so a client can continue a
calculation from a result without display rounding (P-2, P-3); nothing continues
from a currency amount (there is no `ans` in this mode), the result is a quantized
money amount, and the cross rate is a non-terminating ratio whose token would be a
long fraction with no consumer. Errors: `INVALID_REQUEST`, `INVALID_AMOUNT` (400);
`UNSUPPORTED_CURRENCY` (422); `RATES_UNAVAILABLE` (503). The numbers above are
illustrative; real values come from the provider.

### 6.6 `GET /health` (M1)

Response `200`: `{ "status": "ok" }`. It does not touch the provider, so
service health never depends on a third party.

### 6.7 Error envelope

```json
{
  "error": {
    "code": "DIVISION_BY_ZERO",
    "message": "Cannot divide by zero",
    "position": 5
  }
}
```

`position` appears only for expression errors and counts Unicode code points
from zero. `message` is safe to show to users. `code` is stable and is what
clients and tests branch on.

| Code | Status | From | Meaning |
|---|---|---|---|
| `INVALID_REQUEST` | 400 | M1 | Malformed JSON, unknown or missing field |
| `INVALID_OPERAND` | 400 | M1 | A number is not acceptable (also an invalid `ans`) |
| `INVALID_ANGLE_UNIT` | 400 | M1 | Not `degrees` or `radians` |
| `UNSUPPORTED_MEDIA_TYPE` | 415 | M1 | Content-Type is not JSON |
| `PAYLOAD_TOO_LARGE` | 413 | M1 | Body over 16 KiB |
| `METHOD_NOT_ALLOWED` | 405 | M1 | Wrong HTTP method |
| `NOT_FOUND` | 404 | M1 | Unknown API path |
| `DIVISION_BY_ZERO` | 422 | M1 | Divisor zero, or zero to a negative power |
| `DOMAIN_ERROR` | 422 | M1 | Input outside a function's domain |
| `OUT_OF_RANGE` | 422 | M1 | Result magnitude beyond supported range |
| `SYNTAX_ERROR` | 422 | M1 | Expression cannot be parsed, or wrong argument count |
| `UNKNOWN_IDENTIFIER` | 422 | M1 | Unknown function or constant |
| `EXPRESSION_TOO_COMPLEX` | 422 | M1 | Too long or too deeply nested |
| `INTERNAL` | 500 | M1 | Unexpected error |
| `UNKNOWN_OPERATION` | 400 | M2 | Operation name not supported |
| `INVALID_OPERAND_COUNT` | 400 | M2 | Wrong number of operands for the operation |
| `INVALID_AMOUNT` | 400 | M3 | Amount missing, malformed, negative or too large |
| `UNSUPPORTED_CURRENCY` | 422 | M3 | Code not offered by the provider |
| `RATES_UNAVAILABLE` | 503 | M3 | No usable rates (provider down and no recent cache) |

The M2 and M3 codes are created by their own feature packages with `apperr.New`
(section 7.1, item 3) and are not added to the shared constants in `apperr`, so
two modes built in parallel never edit the same list.

## 7. Modules and extension points

Each mode is a module with its own files. Modules depend on the shared
foundation and never on each other. The extension points below are the only
places where a mode is attached to the application, so modes can be built and
reviewed independently.

### 7.1 Backend extension points

1. **A feature file.** `httpapi/<feature>.go` implements `Feature` and defines
   the small interfaces it needs from domain packages. Its tests use
   `httptest` against the real router.
2. **Domain code.** New domain behaviour lives in its own package (`currency`)
   or file (`calc/apply.go`), importing only what section 4.1 allows.
3. **Errors.** New codes are created with `apperr.New(kind, code, message)`,
   and the code constants live in the feature's own package (or its handler
   file), not in `apperr`. No central switch or list needs editing.
4. **Registration.** One entry in `cmd/server/features.go`, on the line marked
   for the mode. `features(env)` receives the environment and logger and may
   return an error.
5. **Configuration.** A package that needs settings loads its own (for
   example `currency.LoadConfig`).
6. **Contract fixtures.** One file in `contract/` per endpoint group. The backend
   replay (`httpapi/contract_test.go`) needs a builder for every file, which the
   feature registers from its own test file with `registerFixture(file, build)`.
   A case may name a `state` (for example `fresh`, `stale` or `unavailable`); the
   builder is called once per state and receives it, so a feature whose answer
   depends on outside data covers all its conditions without changing the shared
   replay.

### 7.2 Frontend extension points

1. **A mode folder.** `modes/<mode>/` holds the view, hook, pure logic and
   tests. It imports only `components/`, `lib/`, `api/` (through
   `useServices()`) and `styles/`.
2. **A feature API.** `api/<feature>.ts` defines the interface and the `fetch`
   implementation.
3. **Registration.** One entry in `modes/registry.ts` and three lines in
   `api/services.ts` (import, interface member, factory entry), each on its own
   marked line. A mode keeps its wire types in its own `api/<feature>.ts`, not in
   `api/types.ts`.
4. **Shared UI.** Use `CalculatorShell`, `Display`, `Key`, `Keypad`,
   `ErrorMessage`, `LiveRegion` and the tokens in `styles/tokens.css`. New
   shared parts are added to the foundation, never copied into a mode.
5. **Tests.** Use `renderWithServices`, `fakeServices({ <feature>: fake })`, the
   contract-replaying fetch fake (`forState` for stateful fixtures) and the
   accessibility helpers from `test/`. Provide only the feature under test.

### 7.3 File ownership by milestone

| Area | M1 | M2 (Simple) | M3 (Currency) |
|---|---|---|---|
| Backend domain | `apperr`, `calc`, `expr`, `config` | `calc/apply.go` and tests | `currency/**` |
| Backend HTTP | core, `evaluate.go`, `health.go` | `operations.go` | `currency.go` |
| Backend wiring | `cmd/server/*` | one entry in `features.go` | one entry in `features.go` |
| Frontend foundation | shell, `components/`, `lib/`, `styles/`, `test/`, `api/http.ts`, `types.ts`, `services.ts` | none | none |
| Frontend feature | `api/scientific.ts`, `modes/scientific/**` | `api/operations.ts`, `modes/simple/**` | `api/currency.ts`, `modes/currency/**` |
| Frontend wiring | `registry.ts`, `services.ts` | one entry in each | one entry in each |
| Contract | `health.json`, `evaluate.json` | `operations.json` | `currencies.json`, `convert.json` |
| Documentation | all three documents | status rows and mode sections | status rows, final pass |

The wiring lists are ordered to match the tab order (Simple, Scientific,
Currency), so the Simple entry lands before the Scientific one and the
Currency entry after it. Insertions by different modules therefore fall in
different places and merge without conflict. Shared foundation files change
only additively, and any change a module needs there is made small and
explicit.

### 7.4 Enforcement

- **Architecture test.** `internal/architecture` parses the imports of every
  backend package and fails if a package imports anything outside its allowed
  set (section 4.1), or if `expr` and `currency` import each other.
- **Lint rules.** An ESLint `no-restricted-imports` configuration forbids a
  mode from importing another mode, and forbids `components/` and `lib/` from
  importing `modes/` or `api/`.
- **Contract fixtures.** Backend handler tests replay every fixture in
  `contract/` through the real router; frontend API tests replay the same files
  through a fake `fetch`. A change to the wire format therefore fails whichever
  side was not updated.

### 7.5 Shared seams for independent modes

These changes to the M1 foundation exist so that Simple and Currency can be built
in parallel and each touches only its own files and its own marked lines. They are
implemented and tested in the baseline; nothing in this section is a mode feature.

| Seam | Where | Effect |
|---|---|---|
| `fakeServices(overrides)` | `frontend/src/test/render.tsx` | Tests provide only the feature they exercise; `servicesWith` stays as the Scientific shorthand. Adding a member to `ApiServices` no longer breaks, or requires editing, existing tests or the helper |
| `forState(fixture, state)` and the `state` field of a contract case | `frontend/src/test/contract.ts` | Stateful fixtures (fresh, stale, unavailable) are replayed per state, even when cases share a request |
| `registerFixture(file, build)` and per-state builders | `backend/internal/httpapi/contract_test.go` | Every `contract/*.json` must have a builder; each feature registers its own files, so the shared replay never changes again |
| `features(env featureEnv) ([]httpapi.Feature, error)` | `backend/cmd/server/features.go`, `main.go` | Features can load their own settings and fail startup clearly; the registration lines are separated so parallel edits merge |
| Import marker lines | `frontend/src/api/services.ts` | Each mode owns three separated lines (import, member, entry) |
| Feature-owned error codes and wire types | convention, section 7.1 and 7.2 | `apperr.go` and `api/types.ts` are not edited by a mode |

The remaining overlaps between two parallel modes are documentation only (status
rows, each mode's own sections and decision rows); the later mode reconciles them
when it is rebased onto the earlier one.

## 8. Testing architecture

| Layer | Tools | What is tested |
|---|---|---|
| `calc` | `go test`, table-driven | Every primitive and function including all rows of PRD 8.2 and 8.3, exactness classes, display formatting boundaries (plain versus scientific), token round trip (`Parse(Token(x)) == x`), operand parsing limits, the precision guard, range errors. |
| `expr` | table-driven, `FuzzEvaluate` | Tokens, precedence and associativity, implicit multiplication, function arity, errors with positions, limits, `ans`, no-panic fuzzing. |
| `currency` (M3) | `httptest` provider, injected clock | Provider payload parsing and validation, cache freshness, expiry, stale fallback, back-off, coalescing under concurrency (`-race`), cross-rate maths, rounding. |
| `httpapi` | `httptest` against the real router | Every endpoint, status mapping, strict decoding, limits, headers, method handling, panic recovery, request IDs, static fallback, contract fixtures (one builder per file, one handler per fixture state). |
| Architecture | `go test` | Dependency rules (section 7.4). |
| Frontend logic | Vitest | Expression editing helpers, reducers, `plan` and `settle` (M2), formatting helpers, API client mapping with a fake `fetch`, contract fixtures. |
| Frontend components | Vitest, Testing Library, user-event, jsdom | Each mode with injected fake services: keypad and keyboard flows, loading, error and stale states, tab navigation, hash handling, accessible names and live regions. |
| Integration smoke | Real server plus real browser | Before each milestone commit: start the real backend, exercise the built SPA in a browser at phone and desktop sizes in both colour schemes, and exercise the API with real HTTP requests. |

Every milestone adds regression tests for what came before: M2 reruns the whole
M1 suite, M3 reruns everything. Precision regression tests exist on both sides
of both modes (PRD 9.2). Unit tests use deterministic fixtures and do not
contact external providers. Live connectivity is checked separately.

Commands:

```
# backend (from backend/)
gofmt -l .            # must print nothing
go vet ./...
go test ./... -race -coverprofile=coverage.out
go tool cover -func=coverage.out
go tool cover -html=coverage.out -o coverage.html

# frontend (from frontend/)
npm run lint
npm run typecheck
npm run test:coverage
npm run build
```

`-race` needs a C toolchain on Windows. If none is available locally, the same
command runs inside a Go container instead, and the verification notes say
where it ran. Coverage figures in documents and in CI artifacts come only
from actual test runs.

### 8.1 Continuous integration

`.github/workflows/ci.yml` defines native Linux and Windows quality gates,
Linux race and fuzz tests, production Docker checks and browser smoke tests.
The scripts in `tests/verification/` exercise the built application against
real HTTP endpoints and a deterministic fake provider. A separate live-provider
job checks Frankfurter connectivity. Coverage and verification evidence are
uploaded as artifacts tied to the tested commit. All four jobs passed in
[run 50014085583](https://github.com/ekamal22/Calculator/actions/runs/50014085583) on the integrated application baseline
`e536e05d1c7673176c8524714350cfde3fe4e386`. The
[README integrated verification results](README.md#integrated-verification-results)
record measurements and artifact links. The documentation-only revision
(`cf98269`) did not change the verified application or tests and also passed
all four jobs in
[run 50019070164](https://github.com/ekamal22/Calculator/actions/runs/50019070164),
followed by the documentation-only commit `7dd9213`, which passed
[run 50028803140](https://github.com/ekamal22/Calculator/actions/runs/50028803140).
These runs precede the accessibility follow-up. All four jobs passed in
[run 50031501175](https://github.com/ekamal22/Calculator/actions/runs/50031501175) on `8eee909`.
The 390 px checks at 200% root text size passed in both schemes, with
minimum updating-text contrast of 7.25:1 and 8.58:1 respectively. See
[the verification report](reports/verification.md) for final coverage and
archived evidence.

Outside CI, 7,732 local checks passed with zero failures against the production
image: Chrome 158 touch emulation (4,584), WebKit 26.6 touch emulation (2,768,
which is not Safari) and one physical Android phone with Chrome 158 (380 checks,
234 taps). The [README](README.md#local-browser-and-device-checks) lists the scope.

## 9. Build and deployment

**Local development.** Run the Go server and the Vite dev server in two
terminals (commands in the README).

**Docker (M1, re-verified M3).** One multi-stage `Dockerfile`:

1. A Node stage runs `npm ci` and `npm run build`.
2. A Go stage builds a static binary (`CGO_ENABLED=0`, trimmed, stripped).
3. The final stage is a minimal non-root image containing the binary and the
   built SPA, with `STATIC_DIR` set, port 8080 exposed and the `-healthcheck`
   flag as the container health check.

Base image tags are pinned after confirming they exist (`golang:1.27`,
`node:24-alpine` and distroless static images were confirmed on 2026-12-16).
The result is one container serving UI and API from one origin. Docker is
optional for the assessment: a Docker-specific failure is recorded in the
verification notes and does not block a milestone.

## 10. Decision log

| # | Decision | Alternatives considered | Rationale |
|---|---|---|---|
| D1 | Go standard library only on the backend | Gin, Echo, chi; testify | Go 1.22+ `ServeMux` patterns cover the routing needs; zero dependencies means nothing to audit and a trivial build. |
| D2 | Backend performs all calculation | Evaluate in the browser, call the API only for some operations | It is the assessment's premise, centralises the precision policy, and makes the API the single tested source of truth. |
| D3 | Responses carry both a display string and an exact token; requests accept either | Feed the rounded display back; use 34-digit decimals as internal values; symbolic algebra | Rounded feedback loses precision (`1/3*3`). Fixed-width decimals would still leave a residual (`0.999...9`) that only display rounding hides. Exact rationals make `1/3*3` exactly `1` with no snapping, keep the API stateless and the backend authoritative, and need no dependency. |
| D4 | `big.Rat` values, exact algorithms for exact cases, `float64` bridge for the rest | Plain `float64`; `shopspring/decimal`; arbitrary-precision floats | Exact decimals without a dependency; transcendental functions need floats anyway, and the shortest round-trip decimal makes their results short, stable tokens. |
| D5 | Exact rational powers, roots, integer logarithms and special angles via exact algorithms | Tolerance-based rounding ("snap to integer"); special-casing expressions | Algorithms that decide exactness mathematically never misjudge near-misses, and each is testable on its own. |
| D6 | No result snapping anywhere | Snap tiny values to zero | Hidden tolerances make results untrustworthy; residuals such as `sin(pi)` in radians are documented instead. |
| D7 | Hand-written recursive-descent parser | `expr`, `govaluate` or similar libraries; shunting yard | Full control of precedence, implicit multiplication, error positions and limits; small enough to test exhaustively. |
| D8 | `log(x, base)` with the argument first, plus `ln`, `log`, `log2` | Base-first order as on some calculators; a separate `logb` function | Matches spreadsheets and mainstream languages, keeps one spelling for arbitrary bases. |
| D9 | Two calculation endpoints, `evaluate` and `operations` | One endpoint | Simple mode is a sequence of binary operations; Scientific mode is one expression. Each endpoint has a clear schema and error set. |
| D10 | Immediate execution in Simple mode | Reuse the expression engine with precedence | It is what "conventional calculator" means to users; the contrast with Scientific mode is intentional. |
| D11 | 400 for unreadable requests, 422 for uncomputable ones, mapped by error kind | 400 for everything; a central switch on codes | Lets clients tell programming mistakes from user mathematics, and lets features add codes without editing shared code. |
| D12 | Frankfurter (ECB reference rates) as the provider | open.er-api.com; paid APIs needing a key | No key, no sign-up, stable response shape. Verified reachable on 2026-12-16. The `Provider` interface allows another source later. |
| D13 | One EUR-based table with cross rates | Per-pair upstream calls | One upstream call serves all pairs; the cache is a single value. |
| D14 | Lazy refresh, coalesced, with stale-if-error and back-off | Background refresher; no stale serving | No goroutine lifecycle to manage, an outage degrades gracefully, and the provider is never hammered. |
| D15 | In-memory cache | Redis or file cache | Single stateless instance; a restart merely triggers one fetch. |
| D16 | Go serves the SPA in production | Separate nginx container; CORS | One deployable, one origin, no CORS surface. |
| D17 | Vite plus React, hash-based mode selection, lazy-loaded modes | Next.js, CRA, React Router | A static SPA is all that is needed; three views do not justify a router; lazy loading keeps the first load small. |
| D18 | Mode registry and service composition as the only wiring points | Modes edit `App` and a monolithic client | Modes can be built independently with minimal merge conflicts. |
| D19 | `apperr` package with error kinds | Per-package error types mapped by a central switch | One small shared type makes status mapping generic and keeps domain packages free of HTTP knowledge. |
| D20 | Shared contract fixtures read by both test suites | OpenAPI spec only; no shared artefact | Executable on both sides, so drift fails a test instead of a review. |
| D21 | CSS Modules and shared design tokens | Tailwind, component libraries | No runtime dependencies, small payload, consistent look across independently built modes, full control of accessibility and theming. |
| D22 | `useReducer` and pure planning functions | Redux, Zustand | State is local to each mode; pure functions are the easiest thing to test. |
| D23 | Injected services in tests | Mock Service Worker | Fewer dependencies, faster tests; the HTTP client itself is tested with a fake `fetch`. |
| D24 | Degrees by default | Radians | Matches common calculators and everyday expectations. |
| D25 | Browser-only history | Server-side history | No persistence layer is needed (privacy and scope). |
| D26 | Milestone order: foundation and Scientific, then Simple, then Currency | Simple first | The expression engine and numeric model are the most complex and risky parts and define the shared interfaces; building them first lets the simpler modes reuse them. |
| D27 | Docker built and verified in M1, non-blocking | Docker last | A late Docker surprise is the costliest; being optional, it never blocks the core deliverable. |
| D28 | Radian `sin(pi) = 0` by tracking exact multiples of `pi` (a `Q * pi` tag in the evaluator) plus exact angle reduction | Tolerance snapping; a symbolic engine; accepting `1.22e-16` | Snapping is forbidden (P-7) and a symbolic engine is out of scope. The tag is a small, mathematically exact model that fixes the cases people actually type (`sin(pi)`, `cos(pi/2)`, `tan(pi/2)`) and is bounded to `Q * pi`. |
| D29 | Plain-radian angles are reduced with `pi` at 1700 bits | Reducing with the 34-digit constant | A coarse `pi` makes `sin(3.14159265358979)` wrong in its first digit; a one-time high-precision constant fixes it at negligible cost. |
| D30 | `apperr` has eight Kinds, including 404, 405, 413, 415 and 500 | Three Kinds plus ad hoc statuses in `httpapi` | One central Kind-to-status table covers every HTTP-level error, so no handler chooses a status. |
| D31 | Recovery middleware inside the access log | Outermost recovery as drafted | A panic is then logged as status 500 with its request ID. |
| D32 | TypeScript 6.0.3, no `eslint-plugin-jsx-a11y` | TypeScript 7 (latest); the plugin | typescript-eslint supports TypeScript below 6.1, and the plugin's peer range stops at ESLint 9. Accessibility is checked with axe-core in the component tests instead. |
| D33 | Exponent notation requires `e` directly after the digits (`2e-3`); `2 e-3` is `2 * e - 3` | Treating every `e` as the constant | Removes the ambiguity between a number and the constant `e` with a single lexical rule. |
| D34 | Expression errors carry a code-point position, including evaluation errors (the operator or function position) | Positions for syntax errors only | The UI can mark the offending character for every error that has one. |
| D35 | `ln`, `log`, `exp` and non-exact powers are computed from the exact rational operand with their own 192-bit `atanh` and Taylor series, and keep 34 significant digits | `math.Log1p` on `float64` operands; the `float64` bridge for everything | A float64 image of `1 + 1e-20` is `1`, so `ln`, `log` and large powers lost the digits that decide the answer; `exp(y * ln x)` with an exact `ln x` is stable for any `x` near 1 and any exponent. About 150 lines, standard library only. |
| D36 | Changing the angle unit drops a displayed result or error and cancels a pending request; `ans` and the history are kept, and the reducer refuses an answer computed in another unit | Leaving the result on screen; recalculating automatically | A result belongs to the unit it was computed in; showing it under the other unit is wrong, and a silent recalculation would hide the change. `ans` is a plain number and each history entry records its own unit. |
| D37 | `pi` stays an exact multiple through identity operations (`+ 0`, `- 0`, `* 1`, `/ 1`, `^ 1`) and `abs` | Exact `pi^n` monomials; a symbolic engine | Covers the identities users write without turning the evaluator into algebra. |
| D38 | The field shows calculator notation: keys insert `π × ÷ − √( ∛( sin⁻¹( Ans`, the backend lexer and parser accept those symbols as aliases, and the frontend sends the text unchanged | Translating the symbols to ASCII in the frontend before sending; showing ASCII in the field | No translation layer means no position mapping for error highlighting (`pi` and `π` differ in length), history and `exact` round trips are verbatim, pasted text from other calculators works, and the ASCII forms keep working. Costs six aliases in the backend. |
| D39 | Simple mode uses a pure plan/settle state engine and a FIFO request queue | Concurrent requests or local arithmetic | Every key is applied in order; exact tokens survive chaining and repeated equals. |
| D40 | Relative percent is a single rational operation, with one precision guard at its end | Multiply then divide as two guarded operations | Prevents unnecessary intermediate overflow and rounding. |
| D41 | Backspace edits a typed entry only; a digit replaces a computed result | Editing the rounded display and implicitly reusing it as exact | Continuation always retains the actual backend token. |
| D42 | Simple uses a four-column keypad and a mode-local 28rem card maximum | The wide Scientific layout | Compact familiar everyday calculator without changing shared components or tokens. |
| D43 | Currency `result` is rounded once, by the service, to the target currency's minor units; `rate` is given to 6 significant digits; no `exact` field | A six-decimal result rounded again in the browser; an `exact` token | Two roundings can disagree with one (0.4999995 becomes 0.500000 and then 1, where one rounding gives 0), and the browser must never round. Nothing continues a calculation from a currency amount, so an exact token would have no consumer. |
| D44 | One amount policy in the service and the form: trimmed, `\d{1,15}(\.\d{0,6})?` or `\.\d{1,6}` | Trimming only in the browser; allowing signs, exponents or more decimals; rejecting `.5` and `250.` | `250.` appears while typing and must not flash an error; one rule means the form never sends what the service rejects, and the contract fixtures cover both sides with the same cases. |
| D45 | Feature-owned error codes and wire types: `INVALID_AMOUNT`, `UNSUPPORTED_CURRENCY`, `RATES_UNAVAILABLE` live in `currency`; wire types live in the feature's api file | Adding constants to `apperr` and types to `api/types.ts` | Two modes built in parallel would edit the same lists. `apperr` already states that features add their own codes. |
| D46 | Rate cache ages (TTL, max stale) count from the service's fetch time; the refresh runs in its own goroutine under its own timeout; waiters honour only their own context; `RATES_BACKOFF` is configurable | Ages from the ECB date; refresh under the first caller's context; a fixed back-off | The ECB date is days old over a weekend while the fetch is seconds old. One disconnecting client cannot fail the refresh for the others. Outage and recovery can be exercised in seconds. |
| D47 | The provider payload is validated strictly: status 200, base EUR, parseable date, positive decimals read with `UseNumber`, at most 1 MiB; the names call is optional | Trusting the payload | A bad payload must never replace a good snapshot or reach `float64`; missing names are cosmetic. |
| D48 | Currency is a form mode: reducer plus hooks, 300 ms debounce for typing and immediate sends for discrete actions, a sequence number so only the newest request writes, results drawn from the response and never from the form fields, quiet while hidden | Comparing echoed inputs alone; deriving labels from the form | With inputs A, B, A the first answer for A still matches the form, so only a sequence number stops it overwriting the newer answer; labels from the response make an old result under new labels impossible. |
| D49 | Thousands separators are inserted by a small string helper; no `Intl` | `Intl.NumberFormat` on the result string | `Intl` would round in the browser and varies with the ICU build; the service already rounded. |
| D50 | The Currency result readout is mode-local and wraps | The shared `Display` | At the time of integration the shared display clipped long values; a shared edit would collide with the other mode. D54 also makes the shared display wrap. |
| D51 | Shared seams are built before the parallel phase (section 7.5): `fakeServices`, `forState`, the fixture registry, `features(env)`, import marker lines | Each mode edits the shared helpers and lists as it needs | Removes every shared-file edit that two parallel modes would otherwise make to the same lines. Implemented in the baseline. |
| D52 | Final combined verification runs in CI with evidence tied to the tested commit | Repeating every gate manually | Reproducible cross-platform checks, separate live-provider results and downloadable coverage without committing generated reports. |
| D53 | Shared grids use zero-minimum columns and narrow-screen tabs reduce inline padding and share available width | Hiding horizontal overflow or reducing minimum touch targets | Resolves the 320 px overflow while preserving touch target sizing; the browser test retains its overflow assertion and captures diagnostics. |
| D54 | Visible abbreviations in accessible names, explicit updating text at full contrast, permanent hidden panel containers and wrapping at enlarged text sizes | Dimming text, dangling panel references or clipping labels | Addresses the five local QA findings while retaining lazy mode content, exact calculations and keyboard operation. Regression checks exercise the 390 px viewport at 200% root text size. |

D43 to D50 were implemented and verified on the Currency branch before
integration; D51 was implemented and verified in Commit 1. All are present in
the integrated application. D52 and D53 passed combined automated verification
in [run 50014085583](https://github.com/ekamal22/Calculator/actions/runs/50014085583).

## 11. Known limitations

- `ln`, `log`, `exp` and non-exact powers keep 34 significant digits. The other
  irrational results (`sqrt`, `cbrt`, trigonometry, hyperbolics, inverse
  functions) carry about 16 to 17 correct digits, not arbitrary precision. After
  cancellation a small residual can show, for example `sqrt(2)^2 - 2` is about
  `1.4e-16` and `sqrt(1 + 1e-20) - 1` is `0` (true value about `5e-21`).
- A value closer to 1 than about `1e-154` does not survive the 512-bit guard:
  `1 + 1e-200` is rounded to 34 digits, which is `1`, so `ln(1 + 1e-200)` is `0`.
- In radian mode `sin(pi)`, `cos(pi/2)` and `tan(pi/2)` are exact (`0`, `0`,
  `DOMAIN_ERROR`) because the evaluator tracks exact multiples of `pi`
  (section 4.2), including through identity operations (`pi + 0`, `pi * 1`,
  `abs(-pi)`). The tag is lost when a result travels as `ans` or when an
  operation cannot keep it, so `sin(ans)` after `pi` gives about `-1.2e-34`, the
  sine of the stored 34-digit `pi`.
- Exact values are bounded: beyond 512 bits they are rounded to 34 significant
  digits, so `100!/98!` displays `9900` but is not carried as exactly `9900`.
  Integer powers up to 1000 stay exact while the result is under about 60000
  bits; larger exponents are computed in 192-bit arithmetic and keep 34
  digits.
- `2e-3` is exponent notation (`0.002`); write `2 e-3` for `2 * e - 3`.
- Currency mode: exchange rates are daily reference rates
  published once per working day, not real-time or tradable quotes, and cover
  about 30 currencies. A result is rounded to the currency's minor units, so an
  amount worth less than one minor unit shows as `0.00` or `0.01`; the unit rate
  (6 significant digits) carries the precision.
- There is no rate limiting or authentication; a public deployment would need
  both.
- Currency mode: the rate cache is per process, so several
  instances would each keep their own.
- `%` in Scientific mode is a plain divide-by-100 by design.
- Automated browser and accessibility checks do not establish actual
  screen-reader speech, which was not tested. Touch behaviour was checked on one
  physical Android phone and in browser emulation (WebKit emulation is not
  Safari); no iOS device was tested. Full accessibility conformance is not
  claimed and personal acceptance is pending.
- The earlier physical Android and WebKit emulation runs preceded the
  targeted accessibility correction. Their results are historical, not a
  claim of repeated physical verification on this revision.

## 12. Implementation status

This table is updated in each commit. Nothing is marked done until it is
built, tested and verified. Measured test and coverage results are in the
[README](README.md#integrated-verification-results).

| Component | Milestone | Status |
|---|---|---|
| README, ARCHITECTURE, PRD (M1 content) | M1 | Implemented and verified |
| Repository structure, Dockerfile | M1 | Implemented and verified |
| Backend: `apperr`, `calc`, `expr`, `config`, `httpapi` core, `cmd/server` | M1 | Implemented and verified |
| API: `health`, `evaluate` | M1 | Implemented and verified |
| Frontend foundation: shell, registry, API layer, shared components, tokens, test utilities | M1 | Implemented and verified |
| Scientific mode | M1 | Implemented and verified |
| Contract fixtures: `health`, `evaluate` | M1 | Implemented and verified |
| Architecture test and lint boundaries | M1 | Implemented and verified |
| Shared seams for parallel modes (section 7.5): `fakeServices`, `forState`, fixture registry, `features(env)`, import markers | M1 | Implemented and verified |
| Backend: `calc/apply.go`, API: `operations` | M2 | Implemented; combined automated verification passed |
| Simple mode | M2 | Implemented; combined automated verification passed |
| Contract fixture: `operations` | M2 | Implemented; combined automated verification passed |
| Backend: `currency`, API: `currencies`, `convert` | M3 | Implemented; combined automated verification passed |
| Currency mode | M3 | Implemented; combined automated verification passed |
| Continuous integration and verification scripts | M3 | Implemented; combined automated verification passed |
| Coverage reports | M3 | Coverage targets met; CI artifacts available |
| Docker re-verification with all modes | M3 | Production build, HTTP, browser and outage checks passed |
