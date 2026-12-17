"""A controllable stand-in for the Frankfurter API, for outage testing.

It serves the real payloads captured in backend/internal/currency/testdata and a
control endpoint, so a test can make the "provider" fail, hang or return junk:

    python fake_provider.py [--port 18090] [--testdata PATH]

    GET /__mode?m=up          normal answers
    GET /__mode?m=down        HTTP 503 for the API paths
    GET /__mode?m=garbage     HTTP 200 with a body that is not JSON
    GET /__mode?m=empty       HTTP 200 with no rates
    GET /__mode?m=slow&ms=900 normal answers after a delay
    GET /__stats              {"latest": n, "currencies": n, "mode": "..."} request counts

It binds to all interfaces so a container can reach it as host.docker.internal.
"""
import argparse
import json
import os
import threading
import time
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from urllib.parse import parse_qs, urlparse

state = {"mode": "up", "ms": 0, "latest": 0, "currencies": 0}
lock = threading.Lock()


def make_handler(testdata):
    def read(name):
        with open(os.path.join(testdata, name), "rb") as f:
            return f.read()

    class Handler(BaseHTTPRequestHandler):
        def log_message(self, *args):
            pass

        def send(self, status, body, ctype="application/json"):
            self.send_response(status)
            self.send_header("Content-Type", ctype)
            self.send_header("Content-Length", str(len(body)))
            self.end_headers()
            self.wfile.write(body)

        def do_GET(self):
            url = urlparse(self.path)
            query = parse_qs(url.query)
            if url.path == "/__mode":
                with lock:
                    state["mode"] = query.get("m", ["up"])[0]
                    state["ms"] = int(query.get("ms", ["0"])[0])
                self.send(200, b'{"ok":true}')
                return
            if url.path == "/__stats":
                with lock:
                    self.send(200, json.dumps(state).encode())
                return
            if url.path not in ("/v1/latest", "/v1/currencies"):
                self.send(404, b'{"message":"not found"}')
                return
            with lock:
                mode, delay = state["mode"], state["ms"]
                state["latest" if url.path == "/v1/latest" else "currencies"] += 1
            if mode == "slow":
                time.sleep(delay / 1000)
            if mode == "down":
                self.send(503, b'{"message":"service unavailable"}')
            elif mode == "garbage":
                self.send(200, b"<html>not json</html>", "text/html")
            elif mode == "empty" and url.path == "/v1/latest":
                self.send(200, b'{"amount":1.0,"base":"EUR","date":"2026-12-16","rates":{}}')
            else:
                self.send(200, read("latest.json" if url.path == "/v1/latest" else "currencies.json"))

    return Handler


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("--port", type=int, default=18090)
    parser.add_argument(
        "--testdata",
        default=os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..",
                             "backend", "internal", "currency", "testdata"),
    )
    args = parser.parse_args()
    server = ThreadingHTTPServer(("0.0.0.0", args.port), make_handler(args.testdata))
    print("fake provider on port", args.port, flush=True)
    server.serve_forever()
