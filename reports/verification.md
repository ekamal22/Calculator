# Final verification report

Date: 2026-12-17

Verified application revision: [`8eee909db41fcdc1b253cc9c89c0b15714532170`](https://github.com/ekamal22/Calculator/commit/8eee909db41fcdc1b253cc9c89c0b15714532170).

[GitHub Actions run 50031501175](https://github.com/ekamal22/Calculator/actions/runs/50031501175) completed successfully. All four jobs passed: native Ubuntu, native Windows, Docker/HTTP/browser verification and live Frankfurter connectivity. The later publication revision changes documentation and distribution only.

## Final automated results

| Check | Result |
|---|---|
| Go statement coverage | 95.8% overall |
| Backend domain coverage | calc 96.7%, expr 96.2%, currency 97.5%, httpapi 94.8% |
| Other backend coverage | apperr 100%, config 100%, cmd/server 81.2% |
| Frontend tests | 587/587, 22 files, on both operating systems |
| Frontend coverage | Statements 96.69%, branches 92.66%, functions 99%, lines 99.23% |
| Go static analysis, formatting and race tests | Passed |
| Frontend lint, formatting, type check and build | Passed |
| Linux fuzzing | 1,403,424 expression executions and 494,971 amount executions; total 1,898,395, no failures |
| HTTP acceptance and provider outage suites | Passed, zero failures |
| Docker | Production build, non-root user and health checks passed |
| Live provider | Passed |
| Browser | All 24 mode/viewport/theme configurations passed; 28 screenshots including additional regression states |

Browser viewports: 320, 768 and 1280 px at default text size; 390 px at 200% root text size, in both colour schemes.

## Targeted accessibility regressions

All five findings from the earlier local review were addressed. The final browser and unit checks passed.

| Finding | Correction and verification |
|---|---|
| Scientific Back button | Accessible name includes Back |
| Abbreviated keys | Accessible names include visible abbreviations and descriptive names |
| Currency updating result | Full text opacity; measured minimum contrast 7.25:1 light and 8.58:1 dark |
| Tab panel references | All target containers exist from initial render, with unvisited contents still lazy-loaded |
| Enlarged text clipping | Tabs and long displays reflow at 390 px with 200% root text size in both themes |

The initial follow-up run 50030877386 encountered a colour-parsing error in the test harness. Commit `8eee909` corrected the regular expression, without changing application behaviour or acceptance thresholds.

## Historical local browser and physical-device verification

These checks ran on 2026-12-17 against the production image built from `cf98269`, before the targeted accessibility corrections. They were not repeated on the final revision.

| Method | Scope | Result |
|---|---|---|
| Chrome 158 touch emulation | 10 profiles, portrait and landscape, light and dark, three modes | 4,584 checks, zero failing |
| Playwright WebKit 26.6 touch emulation | 6 profiles, same orientation/theme/mode matrix | 2,768 checks, zero failing |
| Physical Xiaomi Redmi Note 13 Pro | Android 16, Chrome 158, four orientation/theme runs with real OS taps over USB debugging | 380 checks, zero failing, 234 taps |
| Total | Includes informational harness records | 7,732 checks |

The local checks covered responsive layout, touch targets, overlapping controls, long results and expressions, validation, mode switching and state preservation. Dark theme was forced via DevTools in two physical-device runs. Automated accessibility checks included keyboard navigation, focus visibility, live regions, hidden-mode exclusion, ARIA inspection and reduced motion. The review separately identified the five findings listed above.

WebKit emulation is not actual Safari testing. No physical iOS or real screen-reader test was performed. Full accessibility conformance is not claimed. Personal acceptance remains pending.

## Downloadable evidence

The repository release archives the original CI ZIP files without modifying their bytes. The source artifacts expire on 2027-03-17.

| Release asset | Original CI artifact | SHA-256 |
|---|---|---|
| coverage-ubuntu.zip | [Ubuntu coverage](https://github.com/ekamal22/Calculator/actions/runs/50031501175/artifacts/17104862713) | `3cb5458d340415f7a5d8245298d3cdb44e5bde60f3085f051cb724700fc3f95a` |
| coverage-windows.zip | [Windows coverage](https://github.com/ekamal22/Calculator/actions/runs/50031501175/artifacts/17105520291) | `04909cee810cc912c7c24066bcb301da133d2a7594ee607264496fbdff32ae33` |
| docker-and-browser-verification.zip | [Docker and browser evidence](https://github.com/ekamal22/Calculator/actions/runs/50031501175/artifacts/17103564534) | `96ca5b2b596f4d246465a941fb65daf9af7c4d617e64191c9ee83cf721cfdcfe` |

Each coverage archive contains Go HTML coverage, statement profiles and summaries, plus frontend HTML and JSON coverage. The browser archive contains screenshots, HTTP acceptance results, outage logs and browser regression output. Extract the coverage ZIP and open `backend/coverage.html` or `frontend/coverage/index.html`.

[Repository releases](https://github.com/ekamal22/Calculator/releases)
