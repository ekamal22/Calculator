package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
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

func TestServerLifecycle(t *testing.T) {
	port := freePort(t)
	static := t.TempDir()
	if err := os.WriteFile(filepath.Join(static, "index.html"), []byte("<html>ok</html>"), 0o600); err != nil {
		t.Fatal(err)
	}
	env := envOf(map[string]string{
		"PORT": fmt.Sprint(port), "STATIC_DIR": static, "LOG_LEVEL": "error", "SHUTDOWN_TIMEOUT": "2s",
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
