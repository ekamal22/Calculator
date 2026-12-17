"""Checks the PRD section 8.7 currency rows that do not depend on provider state,
against a running server with working rates.

    python currency_rows.py http://127.0.0.1:8080

Provider-dependent rows (stale, unavailable, back-off, concurrency) are checked by
currency_outage_check.py with fake_provider.py. Amounts and codes below follow the
amount policy of ARCHITECTURE 4.5. Results are plausibility and shape checks, not
fixed rates: the rates are whatever the real provider published.
"""
import json
import sys
import urllib.error
import urllib.request

if hasattr(sys.stdout, "reconfigure"):
    sys.stdout.reconfigure(encoding="utf-8")

BASE = (sys.argv[1] if len(sys.argv) > 1 else "http://127.0.0.1:8080").rstrip("/") + "/api/v1"
failures = 0


def call(method, path, body=None, raw=None, ctype="application/json"):
    data = raw if raw is not None else (json.dumps(body).encode() if body is not None else None)
    req = urllib.request.Request(BASE + path, data=data, method=method, headers={"Content-Type": ctype})
    for attempt in range(3):
        try:
            with urllib.request.urlopen(req, timeout=15) as r:
                return r.status, json.loads(r.read()), r.headers
        except urllib.error.HTTPError as e:
            return e.code, json.loads(e.read()), e.headers
        except (ConnectionResetError, ConnectionAbortedError):
            # An early answer (415, 413) can close the connection before the request body is read.
            if attempt == 2:
                raise


def check(name, ok, detail=""):
    global failures
    print(("PASS " if ok else "FAIL ") + name + ("" if ok else f"  [{detail}]"))
    if not ok:
        failures += 1


def convert(amount, frm="USD", to="EUR"):
    return call("POST", "/convert", {"amount": amount, "from": frm, "to": to})


def error_row(name, amount, code, status=400, frm="USD", to="EUR"):
    s, b, _ = convert(amount, frm, to)
    check(name, s == status and b.get("error", {}).get("code") == code, f"{s} {b}")


# 8.7: unknown and malformed codes
error_row("unknown currency code", "1", "UNSUPPORTED_CURRENCY", 422, "XYZ", "EUR")
error_row("unknown target code", "1", "UNSUPPORTED_CURRENCY", 422, "USD", "ABC")
error_row("code that is not three letters", "1", "UNSUPPORTED_CURRENCY", 422, "US", "EUR")
s, b, _ = convert("100", "usd", " eur ")
check("lower-case and padded codes are accepted and normalised", s == 200 and b["from"] == "USD" and b["to"] == "EUR", f"{s} {b}")

# 8.7: the amount policy
for name, amount in [
    ("negative amount", "-5"), ("non-numeric amount", "abc"), ("signed amount", "+5"), ("exponent", "1e3"),
    ("thousands separator", "1,000"), ("inner space", "12 34"), ("16 integer digits", "1234567890123456"),
    ("7 decimals", "0.1234567"), ("decimal point alone", "."), ("empty amount", ""), ("blank amount", "   "),
]:
    error_row(name, amount, "INVALID_AMOUNT")
for name, amount, echo in [("leading decimal point", ".5", ".5"), ("trailing decimal point", "250.", "250."),
                           ("surrounding spaces", " 250 ", "250"), ("largest amount", "999999999999999", "999999999999999"),
                           ("smallest amount", "0.000001", "0.000001")]:
    s, b, _ = convert(amount)
    check(f"accepted: {name}", s == 200 and b["amount"] == echo, f"{s} {b}")
s, b, _ = call("POST", "/convert", raw=b'{"amount":12.5,"from":"USD","to":"EUR"}')
check("a JSON number amount is accepted as text", s == 200 and b["amount"] == "12.5", f"{s} {b}")

# 8.7: values
s, b, _ = convert("0")
check("amount 0 gives 0.00 and still shows the rate", s == 200 and b["result"] == "0.00" and float(b["rate"]) > 0, f"{s} {b}")
s, b, _ = convert("0", "USD", "JPY")
check("amount 0 in a zero-decimal currency gives 0", s == 200 and b["result"] == "0", f"{s} {b}")
s, b, _ = convert("12.345678", "EUR", "EUR")
check("same currency: rate 1, result rounded to minor units", s == 200 and b["rate"] == "1" and b["result"] == "12.35", f"{s} {b}")
s, b, _ = convert("1234.5", "EUR", "JPY")
check("JPY result has no decimals", s == 200 and "." not in b["result"], f"{s} {b}")
s, b, _ = convert("250", "USD", "EUR")
check("a real conversion is plausible and dated", s == 200 and 0.5 < float(b["rate"]) < 1.5 and len(b["rateDate"]) == 10
      and b["fetchedAt"].endswith("Z") and b["stale"] is False and b["source"].startswith("European Central Bank"), f"{s} {b}")
s, b, _ = convert("1", "USD", "EUR")
t, c, _ = convert("1", "EUR", "USD")
check("the two directions are consistent", s == 200 and t == 200 and abs(float(b["rate"]) * float(c["rate"]) - 1) < 1e-4, f"{b} {c}")

# the list
s, b, h = call("GET", "/currencies")
codes = [c["code"] for c in b.get("currencies", [])]
check("currency list: about 30 sorted currencies with names", s == 200 and 25 <= len(codes) <= 40 and codes == sorted(codes)
      and all(c["name"] for c in b["currencies"]) and "EUR" in codes and "USD" in codes, f"{s} {len(codes)}")
check("currency list is not cached", h.get("Cache-Control") == "no-store", str(h.get("Cache-Control")))

# request-level errors
s, b, _ = call("POST", "/convert", {"amount": "1", "from": "USD", "to": "EUR", "extra": 1})
check("unknown field", s == 400 and b["error"]["code"] == "INVALID_REQUEST", f"{s} {b}")
s, b, _ = call("POST", "/convert", {"from": "USD", "to": "EUR"})
check("missing amount", s == 400 and b["error"]["code"] == "INVALID_REQUEST", f"{s} {b}")
s, b, _ = call("POST", "/convert", raw=b"x", ctype="text/plain")
check("non-JSON content type", s == 415, f"{s} {b}")
s, b, _ = call("POST", "/convert", raw=b'{"amount":"' + b"9" * 20000 + b'"}')
check("oversized body", s == 413, f"{s}")
s, b, h = call("GET", "/convert")
check("GET /convert is 405 with Allow: POST", s == 405 and h.get("Allow") == "POST", f"{s} {h.get('Allow')}")
s, b, h = call("POST", "/currencies", {})
check("POST /currencies is 405", s == 405 and "GET" in (h.get("Allow") or ""), f"{s} {h.get('Allow')}")

print("FAILURES:", failures)
sys.exit(1 if failures else 0)
