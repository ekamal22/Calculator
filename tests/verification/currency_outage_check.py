"""Exercises Currency mode through a provider outage, against a running app.

    python currency_outage_check.py APP_URL PROVIDER_CONTROL_URL --ttl 5 --backoff 2 [--cold]

The app must run with RATES_BASE_URL pointing at tools/fake_provider.py, with
RATES_TTL and RATES_BACKOFF equal to the values given here (seconds) and a
RATES_MAX_STALE longer than the whole run. Provider availability is checked
separately from application health: GET /api/v1/health must stay 200 throughout.

Without --cold the app is expected to have fetched rates already (fresh start,
warm-up succeeded). With --cold the provider must be set "down" before the app
starts; the script then checks the 503, brings the provider up and checks the
recovery after the back-off.
"""
import argparse
import json
import sys
import threading
import time
import urllib.error
import urllib.request

failures = []


def check(ok, what, detail=""):
    print(("PASS " if ok else "FAIL ") + what + (f"  [{detail}]" if detail and not ok else ""), flush=True)
    if not ok:
        failures.append(what)


def request(url, body=None):
    data = json.dumps(body).encode() if body is not None else None
    req = urllib.request.Request(url, data=data, method="POST" if body is not None else "GET",
                                 headers={"Content-Type": "application/json"})
    try:
        with urllib.request.urlopen(req, timeout=15) as r:
            return r.status, json.loads(r.read())
    except urllib.error.HTTPError as e:
        return e.code, json.loads(e.read())


def main():
    p = argparse.ArgumentParser()
    p.add_argument("app")
    p.add_argument("control")
    p.add_argument("--ttl", type=float, required=True)
    p.add_argument("--backoff", type=float, required=True)
    p.add_argument("--cold", action="store_true")
    a = p.parse_args()
    app, control = a.app.rstrip("/") + "/api/v1", a.control.rstrip("/")

    def mode(m, ms=0):
        request(f"{control}/__mode?m={m}&ms={ms}")

    def stats():
        return request(f"{control}/__stats")[1]

    def convert(amount="250", frm="USD", to="EUR"):
        return request(f"{app}/convert", {"amount": amount, "from": frm, "to": to})

    def healthy():
        status, body = request(f"{app}/health")
        return status == 200 and body.get("status") == "ok"

    if a.cold:
        mode("down")
        status, body = convert()
        check(status == 503 and body["error"]["code"] == "RATES_UNAVAILABLE",
              "cold start, provider down: convert answers 503 RATES_UNAVAILABLE", f"{status} {body}")
        status, body = request(f"{app}/currencies")
        check(status == 503 and body["error"]["code"] == "RATES_UNAVAILABLE",
              "cold start, provider down: currencies answers 503", f"{status} {body}")
        check(healthy(), "provider down: GET /health is still 200")
        status, body = request(f"{app}/evaluate", {"expression": "2+2"})
        check(status == 200 and body["result"] == "4", "provider down: the calculators still work")
        hits = stats()["latest"]
        convert()
        check(stats()["latest"] == hits, "inside the back-off the provider is not called again")
        mode("up")
        time.sleep(a.backoff + 0.7)
        status, body = convert()
        check(status == 200 and body["stale"] is False and body["result"] == "233.56",
              "provider back up: after the back-off conversions work again", f"{status} {body}")
        return finish()

    # fresh start
    mode("up")
    status, first = convert()
    check(status == 200 and first["stale"] is False and first["result"] == "233.56",
          "fresh rates convert 250 USD to 233.56 EUR", f"{status} {first}")
    check(first["rateDate"] == "2026-12-16" and first["fetchedAt"].endswith("Z"),
          "the response carries the ECB date and the retrieval time separately")

    # outage inside the TTL: nothing changes, the provider is not asked
    mode("down")
    hits = stats()["latest"]
    status, body = convert()
    check(status == 200 and body["stale"] is False and stats()["latest"] == hits,
          "provider down, cache still fresh: served fresh, provider not called")

    # outage after the TTL: stale, with the old fetch time
    time.sleep(a.ttl + 0.5)
    status, body = convert()
    check(status == 200 and body["stale"] is True and body["fetchedAt"] == first["fetchedAt"]
          and body["rateDate"] == first["rateDate"] and body["result"] == "233.56",
          "provider down, cache expired: served stale with the original fetch time", f"{status} {body}")
    check(healthy(), "provider down: GET /health is still 200")
    check(request(f"{app}/currencies")[1].get("stale") is True, "the currency list is flagged stale too")

    # back-off: no hammering
    hits = stats()["latest"]
    for _ in range(5):
        convert()
    check(stats()["latest"] == hits, "inside the back-off the provider is not called again", f"{hits} -> {stats()['latest']}")

    # garbage and empty payloads do not replace the good snapshot
    for bad in ("garbage", "empty"):
        mode(bad)
        time.sleep(a.backoff + 0.7)
        status, body = convert()
        check(status == 200 and body["stale"] is True and body["fetchedAt"] == first["fetchedAt"],
              f"provider returns a {bad} payload: the previous snapshot is kept and served stale", f"{status} {body}")

    # recovery after the back-off
    mode("up")
    time.sleep(a.backoff + 0.7)
    status, body = convert()
    check(status == 200 and body["stale"] is False and body["fetchedAt"] != first["fetchedAt"],
          "provider back up: after the back-off the rates are fresh again", f"{status} {body}")

    # a cold cache under concurrent load makes exactly one upstream request
    time.sleep(a.ttl + 0.5)  # expire the snapshot
    mode("slow", 800)
    before = stats()["latest"]
    results = []

    def worker():
        results.append(convert())

    threads = [threading.Thread(target=worker) for _ in range(40)]
    for t in threads:
        t.start()
    for t in threads:
        t.join()
    after = stats()["latest"]
    check(after - before == 1, "40 concurrent requests on an expired cache make exactly one upstream request",
          f"{after - before} requests")
    check(len(results) == 40 and all(s == 200 and not b["stale"] for s, b in results),
          "all 40 concurrent requests were answered with fresh rates", f"{len(results)} completed")
    mode("up")
    return finish()


def finish():
    print("FAILURES:", len(failures))
    return 1 if failures else 0


if __name__ == "__main__":
    sys.exit(main())
