import json, sys, urllib.error, urllib.request

# Results contain non-ASCII symbols; keep working when output is redirected on Windows.
if hasattr(sys.stdout, "reconfigure"):
    sys.stdout.reconfigure(encoding="utf-8")

# Usage: python prd_rows.py [base-url]   (default http://127.0.0.1:8080)
BASE = (sys.argv[1] if len(sys.argv) > 1 else "http://127.0.0.1:8080").rstrip("/") + "/api/v1/evaluate"

def call(body, raw=None, ctype="application/json"):
    data = raw if raw is not None else json.dumps(body).encode()
    req = urllib.request.Request(BASE, data=data, method="POST", headers={"Content-Type": ctype})
    for attempt in range(3):
        try:
            with urllib.request.urlopen(req, timeout=15) as r:
                return r.status, json.loads(r.read())
        except urllib.error.HTTPError as e:
            return e.code, json.loads(e.read())
        except (ConnectionResetError, ConnectionAbortedError):
            if attempt == 2:
                raise

D, R = "degrees", "radians"
# (expression, unit, expected) ; expected: "=value" for result, "!CODE" for error code, "~prefix" for result prefix
rows = [
 ("0.1 + 0.2", D, "=0.3"), ("0.1 + 0.2 - 0.3", D, "=0"), ("1 / 3", D, "=0.333333333333333"),
 ("1/3*3", D, "=1"), ("2/3*3", D, "=2"), ("1/7*7", D, "=1"), ("1/3 + 1/3 + 1/3", D, "=1"),
 ("ans", D, "=0"), ("1/3 - 0.333333333333333", D, "=3.33333333333333e-16"), ("(1/3)^2", D, "=0.111111111111111"),
 ("5 / 0", D, "!DIVISION_BY_ZERO"), ("0 ^ 0", D, "=1"), ("0 ^ -1", D, "!DIVISION_BY_ZERO"), ("(-8) ^ 3", D, "=-512"),
 ("8 ^ (1/3)", D, "=2"), ("27 ^ (2/3)", D, "=9"), ("4 ^ 0.5", D, "=2"), ("(-8) ^ (1/3)", D, "=-2"),
 ("(-8) ^ 0.5", D, "!DOMAIN_ERROR"), ("2 ^ 0.5", D, "=1.4142135623731"), ("sqrt(2)", D, "=1.4142135623731"),
 ("sqrt(0.25)", D, "=0.5"), ("cbrt(-27)", D, "=-3"), ("sqrt(-1)", D, "!DOMAIN_ERROR"),
 ("ln(0)", D, "!DOMAIN_ERROR"), ("ln(-1)", D, "!DOMAIN_ERROR"), ("ln(1)", D, "=0"),
 ("log(1000)", D, "=3"), ("log(1000) - 3", D, "=0"), ("log(0.001)", D, "=-3"),
 ("log(8, 2)", D, "=3"), ("log(81, 3)", D, "=4"), ("log(5, 5)", D, "=1"), ("log(2, 8)", D, "=0.333333333333333"),
 ("log(8, 1)", D, "!DOMAIN_ERROR"), ("log(8, 0)", D, "!DOMAIN_ERROR"), ("log(8, -2)", D, "!DOMAIN_ERROR"),
 ("log(-8, 2)", D, "!DOMAIN_ERROR"), ("log(0, 2)", D, "!DOMAIN_ERROR"),
 ("log(8, 2, 3)", D, "!SYNTAX_ERROR"), ("log()", D, "!SYNTAX_ERROR"), ("log2(8)", D, "=3"), ("asin(2)", D, "!DOMAIN_ERROR"),
 ("sin(30)", D, "=0.5"), ("sin(30)*2 - 1", D, "=0"), ("cos(60)", D, "=0.5"), ("cos(90)", D, "=0"), ("sin(180)", D, "=0"),
 ("tan(45)", D, "=1"), ("tan(90)", D, "!DOMAIN_ERROR"), ("sin(45)", D, "=0.707106781186548"),
 ("asin(1)", D, "=90"), ("asin(0.5)", D, "=30"), ("acos(0.5)", D, "=60"), ("atan(1)", D, "=45"),
 ("sin(pi)", R, "=0"), ("cos(pi/2)", R, "=0"), ("tan(pi/2)", R, "!DOMAIN_ERROR"),
 ("sin(pi + 0)", R, "=0"), ("sin(pi - 0)", R, "=0"), ("cos(pi/2 + 0)", R, "=0"), ("sin(abs(0 - pi))", R, "=0"),
 ("tan(pi/2 + 0)", R, "!DOMAIN_ERROR"),
 ("ln(1 + 1e-20)", D, "=1e-20"), ("ln(1 - 1e-20)", D, "=-1e-20"), ("log(2, 1 + 1e-20)", D, "=69314718055994500000"),
 ("(1 + 1e-20)^1e20", D, "=2.71828182845905"), ("(1 - 1e-20)^1e20", D, "=0.367879441171442"),
 ("exp(1)", D, "=2.71828182845905"), ("exp(710)", D, "!OUT_OF_RANGE"), ("acos(1 - 1e-20)", R, "=1.4142135623731e-10"), ("sin(3.14159265358979)", R, "=3.23846264338328e-15"),
 # radian equivalents of 0,30,45,60,90 degrees
 ("sin(0)", R, "=0"), ("sin(pi/6)", R, "=0.5"), ("cos(pi/3)", R, "=0.5"), ("tan(pi/4)", R, "=1"),
 ("sin(pi/2)", R, "=1"), ("cos(pi/4)", R, "=0.707106781186548"), ("cos(0)", R, "=1"),
 ("5!", D, "=120"), ("0!", D, "=1"), ("3.5!", D, "!DOMAIN_ERROR"), ("(-1)!", D, "!DOMAIN_ERROR"), ("171!", D, "!OUT_OF_RANGE"),
 ("10 ^ 308", D, "!OUT_OF_RANGE"), ("10 ^ 400", D, "!OUT_OF_RANGE"), ("50%", D, "=0.5"),
 ("-2 ^ 2", D, "=-4"), ("2 ^ 3 ^ 2", D, "=512"), ("2 ^ -1", D, "=0.5"), ("2(3+4)", D, "=14"),
 ("2pi", D, "=6.28318530717959"), ("2e3", D, "=2000"), ("2e", D, "=5.43656365691809"),
 ("1/2(3)", D, "=1.5"), ("8/2(2+2)", D, "=16"),
 ("", D, "!SYNTAX_ERROR"), ("   ", D, "!SYNTAX_ERROR"), ("2 +", D, "!SYNTAX_ERROR"), ("(1 + 2", D, "!SYNTAX_ERROR"),
 ("1 + 2)", D, "!SYNTAX_ERROR"), ("2 ** 3", D, "!SYNTAX_ERROR"), ("foo(2)", D, "!UNKNOWN_IDENTIFIER"),
 ("sin()", D, "!SYNTAX_ERROR"), ("sin(1, 2)", D, "!SYNTAX_ERROR"), ("1..2", D, "!SYNTAX_ERROR"), ("1.2.3", D, "!SYNTAX_ERROR"),
 ("1" + "+1" * 300, D, "!EXPRESSION_TOO_COMPLEX"), ("(" * 70 + "1" + ")" * 70, D, "!EXPRESSION_TOO_COMPLEX"),
]
fail = 0
rows += [
 ("\u221a(16) + \u221b(27)", D, "=7"), ("sin\u207b\u00b9(0.5)", D, "=30"), ("cos\u207b\u00b9(0.5)", D, "=60"), ("tan\u207b\u00b9(1)", D, "=45"),
 ("10 \u00f7 4 \u2212 1", D, "=1.5"), ("2 \u00d7 \u03c0 \u00f7 \u03c0", D, "=2"), ("sin(\u03c0)", R, "=0"), ("cos(\u03c0 \u00f7 2)", R, "=0"),
 ("\u221a9", D, "!SYNTAX_ERROR"), ("\u221b8", D, "!SYNTAX_ERROR"),
]
for expr, unit, exp in rows:
    st, body = call({"expression": expr, "angleUnit": unit})
    if exp[0] == "=":
        ok = st == 200 and body.get("result") == exp[1:]
    elif exp[0] == "~":
        ok = st == 200 and body.get("result", "").startswith(exp[1:])
    else:
        ok = st >= 400 and body.get("error", {}).get("code") == exp[1:]
    got = body.get("result") if st == 200 else body.get("error", {}).get("code")
    if not ok:
        fail += 1
    print(("PASS" if ok else "FAIL"), unit[:3], repr(expr[:40]), "->", got, ("" if ok else "(expected %s)" % exp))

# position info for syntax errors
for expr, key in [("(1 + 2", "unmatched ("), ("1 + 2)", "unexpected )"), ("foo(2)", "foo"), ("2 +", "end")]:
    st, body = call({"expression": expr})
    has = "position" in body.get("error", {})
    print("PASS" if has else "FAIL", "position present for", key, body.get("error"))
    fail += 0 if has else 1

# ans via request, exact
st, b = call({"expression": "1/3"}); print("exact", b["exact"])
st, b2 = call({"expression": "ans*3", "ans": b["exact"]}); print("PASS" if b2["result"] == "1" else "FAIL", "ans*3 ->", b2["result"]); fail += b2["result"] != "1"
st, b3 = call({"expression": "ans", "ans": "abc"}); print("PASS" if b3["error"]["code"] == "INVALID_OPERAND" else "FAIL", b3); fail += b3["error"]["code"] != "INVALID_OPERAND"
# request-level errors
for label, args, code in [
  ("unknown field", dict(body={"expression": "1", "x": 1}), "INVALID_REQUEST"),
  ("malformed json", dict(body=None, raw=b"{bad"), "INVALID_REQUEST"),
  ("missing field", dict(body={"angleUnit": D}), "INVALID_REQUEST"),
  ("bad unit", dict(body={"expression": "1", "angleUnit": "grads"}), "INVALID_ANGLE_UNIT"),
  ("non-json", dict(body=None, raw=b"expression=1", ctype="text/plain"), "UNSUPPORTED_MEDIA_TYPE"),
  ("oversize", dict(body=None, raw=json.dumps({"expression": "1", "pad": "x" * 20000}).encode()), "PAYLOAD_TOO_LARGE"),
]:
    st, body = call(**args)
    ok = body.get("error", {}).get("code") == code
    print("PASS" if ok else "FAIL", label, st, body.get("error", {}).get("code"))
    fail += 0 if ok else 1
print("FAILURES:", fail)
sys.exit(1 if fail else 0)
