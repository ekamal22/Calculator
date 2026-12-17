package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func freePort(t *testing.T) int {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}

func envOf(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

// client never keeps connections alive, so a graceful shutdown has nothing to
// wait for.
var client = &http.Client{Transport: &http.Transport{DisableKeepAlives: true}, Timeout: 5 * time.Second}

func waitHealthy(t *testing.T, port int) {
	t.Helper()
	url := fmt.Sprintf("http://127.0.0.1:%d/api/v1/health", port)
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if resp, err := client.Get(url); err == nil {
			resp.Body.Close()
			if resp.StatusCode == 200 {
				return
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("server did not become healthy")
}

// fakeRates serves a tiny Frankfurter-shaped API and counts the calls, so no
// test in this package reaches the real provider.
func fakeRates(t *testing.T) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	var latest atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/latest":
			latest.Add(1)
			fmt.Fprint(w, `{"amount":1.0,"base":"EUR","date":"2026-12-16","rates":{"USD":1.0704,"JPY":173.42}}`)
		case "/v1/currencies":
			fmt.Fprint(w, `{"EUR":"Euro","USD":"United States Dollar","JPY":"Japanese Yen"}`)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv, &latest
}

func TestServerLifecycle(t *testing.T) {
	rates, warmups := fakeRates(t)
	port := freePort(t)
	static := t.TempDir()
	if err := os.WriteFile(filepath.Join(static, "index.html"), []byte("<html>ok</html>"), 0o600); err != nil {
		t.Fatal(err)
	}
	env := envOf(map[string]string{
		"PORT": fmt.Sprint(port), "STATIC_DIR": static, "LOG_LEVEL": "error", "SHUTDOWN_TIMEOUT": "2s",
		"RATES_BASE_URL": rates.URL,
	})

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan int, 1)
	var stdout, stderr bytes.Buffer
	go func() { done <- run(ctx, nil, env, &stdout, &stderr) }()
	waitHealthy(t, port)

	// The real stack answers: evaluate, static fallback, JSON 404.
	resp, err := client.Post(fmt.Sprintf("http://127.0.0.1:%d/api/v1/evaluate", port), "application/json",
		strings.NewReader(`{"expression":"1/3*3"}`))
	if err != nil {
		t.Fatal(err)
	}
	var out struct{ Result, Exact string }
	_ = json.NewDecoder(resp.Body).Decode(&out)
	resp.Body.Close()
	if out.Result != "1" || out.Exact != "1" {
		t.Errorf("evaluate over the wire = %+v", out)
	}
	resp, err = client.Get(fmt.Sprintf("http://127.0.0.1:%d/scientific", port))
	if err != nil {
		t.Fatal(err)
	}
	var page bytes.Buffer
	_, _ = page.ReadFrom(resp.Body)
	resp.Body.Close()
	if !strings.Contains(page.String(), "ok") {
		t.Errorf("static fallback = %q", page.String())
	}

	// Currency mode runs on the same stack: the warm-up fetched the rates once
	// after the server started, and requests are then served from that cache.
	waitFor(t, "the warm-up fetch", func() bool { return warmups.Load() >= 1 })
	resp, err = client.Post(fmt.Sprintf("http://127.0.0.1:%d/api/v1/convert", port), "application/json",
		strings.NewReader(`{"amount":"100","from":"EUR","to":"USD"}`))
	if err != nil {
		t.Fatal(err)
	}
	var conv struct{ Result, Rate, RateDate string }
	_ = json.NewDecoder(resp.Body).Decode(&conv)
	resp.Body.Close()
	if conv.Result != "107.04" || conv.Rate != "1.0704" || conv.RateDate != "2026-12-16" {
		t.Errorf("convert over the wire = %+v", conv)
	}
	if n := warmups.Load(); n != 1 {
		t.Errorf("the provider was fetched %d times, want 1 (warm-up only)", n)
	}

	// The health probe used by the container health check succeeds against it.
	if code := run(context.Background(), []string{"-healthcheck"}, env, &stdout, &stderr); code != 0 {
		t.Errorf("healthcheck = %d: %s", code, stderr.String())
	}

	cancel() // graceful shutdown, as on SIGTERM
	select {
	case code := <-done:
		if code != 0 {
			t.Errorf("exit code = %d: %s", code, stderr.String())
		}
	case <-time.After(5 * time.Second):
		t.Fatal("server did not shut down")
	}
}

func TestHealthcheckFailsWhenNothingListens(t *testing.T) {
	env := envOf(map[string]string{"PORT": fmt.Sprint(freePort(t))})
	var stderr bytes.Buffer
	if code := run(context.Background(), []string{"-healthcheck"}, env, &bytes.Buffer{}, &stderr); code != 1 {
		t.Errorf("exit code = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "unhealthy") {
		t.Errorf("stderr = %q", stderr.String())
	}
}

func TestInvalidConfigurationStopsStartup(t *testing.T) {
	var stderr bytes.Buffer
	code := run(context.Background(), nil, envOf(map[string]string{"PORT": "nope"}), &bytes.Buffer{}, &stderr)
	if code != 2 || !strings.Contains(stderr.String(), "PORT") {
		t.Errorf("code %d, stderr %q", code, stderr.String())
	}
}

func TestUnknownFlag(t *testing.T) {
	var stderr bytes.Buffer
	if code := run(context.Background(), []string{"-nope"}, envOf(nil), &bytes.Buffer{}, &stderr); code != 2 {
		t.Errorf("code = %d", code)
	}
}

func TestPortInUse(t *testing.T) {
	l, err := net.Listen("tcp", ":0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	port := l.Addr().(*net.TCPAddr).Port
	var stderr bytes.Buffer
	code := run(context.Background(), nil, envOf(map[string]string{"PORT": fmt.Sprint(port)}), &bytes.Buffer{}, &stderr)
	if code != 1 || !strings.Contains(stderr.String(), "cannot listen") {
		t.Errorf("code %d, stderr %q", code, stderr.String())
	}
}

func TestFeaturesAreRegistered(t *testing.T) {
	feats, err := features(featureEnv{Getenv: envOf(nil)})
	if err != nil {
		t.Fatal(err)
	}
	if len(feats) == 0 {
		t.Fatal("no features registered")
	}
}

func waitFor(t *testing.T, what string, ok func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if ok() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}

// Provider availability is not application health: with the provider
// unreachable the server still starts and reports healthy, the calculators
// still work, and only Currency answers 503.
func TestAnUnreachableProviderDoesNotStopTheServer(t *testing.T) {
	dead := httptest.NewServer(http.NotFoundHandler())
	deadURL := dead.URL
	dead.Close() // nothing listens at this address any more

	port := freePort(t)
	env := envOf(map[string]string{
		"PORT": fmt.Sprint(port), "LOG_LEVEL": "error", "SHUTDOWN_TIMEOUT": "2s",
		"RATES_BASE_URL": deadURL, "RATES_TIMEOUT": "500ms",
	})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan int, 1)
	var stdout, stderr bytes.Buffer
	go func() { done <- run(ctx, nil, env, &stdout, &stderr) }()
	waitHealthy(t, port)

	post := func(path, body string) (int, string) {
		resp, err := client.Post(fmt.Sprintf("http://127.0.0.1:%d/api/v1%s", port, path), "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var buf bytes.Buffer
		_, _ = buf.ReadFrom(resp.Body)
		return resp.StatusCode, buf.String()
	}
	if code, body := post("/convert", `{"amount":"1","from":"USD","to":"EUR"}`); code != 503 || !strings.Contains(body, "RATES_UNAVAILABLE") {
		t.Errorf("convert = %d %s, want 503 RATES_UNAVAILABLE", code, body)
	}
	if code, body := post("/evaluate", `{"expression":"2+2"}`); code != 200 || !strings.Contains(body, `"result":"4"`) {
		t.Errorf("evaluate = %d %s: the calculators must not depend on the provider", code, body)
	}
	var probeErr bytes.Buffer
	if code := run(context.Background(), []string{"-healthcheck"}, env, &bytes.Buffer{}, &probeErr); code != 0 {
		t.Errorf("healthcheck = %d: %s", code, probeErr.String())
	}

	cancel()
	select {
	case code := <-done:
		if code != 0 {
			t.Errorf("exit code = %d: %s", code, stderr.String())
		}
	case <-time.After(5 * time.Second):
		t.Fatal("server did not shut down")
	}
}

func TestInvalidRatesConfigurationStopsStartup(t *testing.T) {
	for _, c := range []struct{ name, value string }{
		{"RATES_BASE_URL", "not a url"},
		{"RATES_TTL", "soon"},
		{"RATES_BACKOFF", "-1s"},
	} {
		var stderr bytes.Buffer
		env := envOf(map[string]string{"PORT": fmt.Sprint(freePort(t)), c.name: c.value})
		code := run(context.Background(), nil, env, &bytes.Buffer{}, &stderr)
		if code != 2 || !strings.Contains(stderr.String(), c.name) {
			t.Errorf("%s: code %d, stderr %q", c.name, code, stderr.String())
		}
	}
}
