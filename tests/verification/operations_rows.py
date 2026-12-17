"""Checks the PRD section 8.5 rows (the operations endpoint) against a running server.

    python operations_rows.py http://127.0.0.1:8080

Simple mode's key sequences (PRD 8.6) are tested at unit level by the frontend engine tests,
which replay the same contract fixture; this script checks the endpoint rows over HTTP.
"""
import json
import sys
import urllib.error
import urllib.request

if hasattr(sys.stdout, "reconfigure"):
    sys.stdout.reconfigure(encoding="utf-8")

BASE = (sys.argv[1] if len(sys.argv) > 1 else "http://127.0.0.1:8080").rstrip("/") + "/api/v1/operations"
failures = 0


def call(body=None, raw=None, ctype="application/json", method="POST"):
    data = raw if raw is not None else (json.dumps(body).encode() if body is not None else None)
    req = urllib.request.Request(BASE, data=data, method=method, headers={"Content-Type": ctype})
    for attempt in range(3):
        try:
            with urllib.request.urlopen(req, timeout=15) as r:
                return r.status, json.loads(r.read())
        except urllib.error.HTTPError as e:
            return e.code, json.loads(e.read())
        except (ConnectionResetError, ConnectionAbortedError):
            # The server may answer and close before an unread request body is consumed
            # (an early 415, for example); the connection reset is not a verdict.
            if attempt == 2:
                raise


def check(name, ok, detail=""):
    global failures
    print(("PASS " if ok else "FAIL ") + name + ("" if ok else f"  [{detail}]"))
    if not ok:
        failures += 1


def ok_row(name, operation, operands, result, exact):
    status, body = call({"operation": operation, "operands": operands})
    check(name, status == 200 and body.get("result") == result and body.get("exact") == exact, f"{status} {body}")


def error_row(name, operation, operands, status, code):
    s, body = call({"operation": operation, "operands": operands})
    check(name, s == status and body.get("error", {}).get("code") == code, f"{s} {body}")


ok_row("divide 1 by 3", "divide", ["1", "3"], "0.333333333333333", "1/3")
ok_row("multiply 1/3 by 3 continues from the exact token", "multiply", ["1/3", "3"], "1", "1")
ok_row("percent of a base: 10 percent of 200", "percent", ["200", "10"], "20", "20")
ok_row("percent of one operand: 50 percent", "percent", ["50"], "0.5", "1/2")
ok_row("negate an exact token", "negate", ["1/3"], "-0.333333333333333", "-1/3")
ok_row("add decimals exactly", "add", ["0.1", "0.2"], "0.3", "3/10")
ok_row("subtract to zero", "subtract", ["0.3", "0.3"], "0", "0")
ok_row("power", "power", ["2", "10"], "1024", "1024")
ok_row("square root of a perfect square", "sqrt", ["9"], "3", "3")
ok_row("exact continuation 1/3 times 3 is 1", "multiply", ["1/3", "3"], "1", "1")

error_row("wrong operand count", "add", ["1"], 400, "INVALID_OPERAND_COUNT")
error_row("too many operands", "negate", ["1", "2"], 400, "INVALID_OPERAND_COUNT")
error_row("unknown operation", "modulo", ["1", "2"], 400, "UNKNOWN_OPERATION")
for name, operand in [("letters", "abc"), ("empty string", ""), ("NaN", "NaN"), ("Infinity", "Infinity"), ("1e500", "1e500")]:
    error_row(f"invalid operand: {name}", "negate", [operand], 400, "INVALID_OPERAND")
error_row("division by zero", "divide", ["1", "0"], 422, "DIVISION_BY_ZERO")
error_row("square root of a negative number", "sqrt", ["-4"], 422, "DOMAIN_ERROR")

s, body = call(raw=b'{"operation":"add","operands":["1","2"],"extra":1}')
check("unknown field", s == 400 and body["error"]["code"] == "INVALID_REQUEST", f"{s} {body}")
s, body = call(raw=b"x", ctype="text/plain")
check("non-JSON content type", s == 415, f"{s} {body}")
s, body = call(method="GET")
check("GET is 405", s == 405, f"{s} {body}")

print("FAILURES:", failures)
sys.exit(1 if failures else 0)
