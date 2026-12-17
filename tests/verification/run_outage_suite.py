"""Runs the provider outage scenarios against a server binary, on any platform.

    python run_outage_suite.py PATH_TO_SERVER_BINARY

Starts fake_provider.py and the server itself, runs currency_outage_check.py for a warm
start and for a cold start (provider down before the server starts), and always stops what it
started. Exit status 0 means every check passed. Uses 127.0.0.1 throughout (on Windows,
"localhost" can stall for seconds on IPv6, which would distort the timing checks).
"""
import os
import socket
import subprocess
import sys
import time
import urllib.request

HERE = os.path.dirname(os.path.abspath(__file__))
TTL, BACKOFF = 6, 2


def free_port():
    with socket.socket() as s:
        s.bind(("127.0.0.1", 0))
        return s.getsockname()[1]


def get(url):
    with urllib.request.urlopen(url, timeout=5) as r:
        return r.read()


def wait_for(url, seconds=30):
    deadline = time.time() + seconds
    while time.time() < deadline:
        try:
            get(url)
            return
        except Exception:
            time.sleep(0.3)
    raise SystemExit(f"timed out waiting for {url}")


def main():
    if len(sys.argv) != 2:
        raise SystemExit(__doc__)
    server = os.path.abspath(sys.argv[1])
    provider_port, app_port = free_port(), free_port()
    provider_url = f"http://127.0.0.1:{provider_port}"
    app_url = f"http://127.0.0.1:{app_port}"
    started = []

    def start(cmd, env=None):
        proc = subprocess.Popen(cmd, env=env, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
        started.append(proc)
        return proc

    def stop(proc):
        proc.terminate()
        try:
            proc.wait(timeout=10)
        except subprocess.TimeoutExpired:
            proc.kill()
        if proc in started:
            started.remove(proc)

    env = dict(os.environ, PORT=str(app_port), LOG_LEVEL="warn", RATES_BASE_URL=provider_url,
               RATES_TTL=f"{TTL}s", RATES_BACKOFF=f"{BACKOFF}s", RATES_MAX_STALE="10m", RATES_TIMEOUT="3s")
    check = [sys.executable, os.path.join(HERE, "currency_outage_check.py"), app_url, provider_url,
             "--ttl", str(TTL), "--backoff", str(BACKOFF)]
    status = 0
    try:
        start([sys.executable, os.path.join(HERE, "fake_provider.py"), "--port", str(provider_port)])
        wait_for(provider_url + "/__stats")

        print("=== scenario 1: warm start, then an outage", flush=True)
        app = start([server], env)
        wait_for(app_url + "/api/v1/health")
        time.sleep(1)  # let the warm-up fetch finish
        status |= subprocess.call(check)
        stop(app)

        print("=== scenario 2: cold start with the provider down", flush=True)
        get(provider_url + "/__mode?m=down")
        app = start([server], env)
        wait_for(app_url + "/api/v1/health")
        status |= subprocess.call(check + ["--cold"])
        stop(app)
    finally:
        for proc in list(started):
            stop(proc)
    print("OUTAGE SUITE:", "PASSED" if status == 0 else "FAILED")
    return status


if __name__ == "__main__":
    sys.exit(main())
