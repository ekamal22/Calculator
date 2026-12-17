package currency

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

// testdata/latest.json and testdata/currencies.json are real responses captured
// from the Frankfurter API on 2026-12-17 (rate date 2026-12-16). No test calls
// the real service: they are served by httptest.

func readTestdata(t testing.TB, name string) string {
	t.Helper()
	raw, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

type reply struct {
	status int
	body   string
	delay  time.Duration
}

// providerServer serves the given replies by path and records the paths asked.
func providerServer(t *testing.T, replies map[string]reply) (*Frankfurter, *[]string) {
	t.Helper()
	var paths []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		rep, ok := replies[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		time.Sleep(rep.delay)
		if rep.status == 0 {
			rep.status = http.StatusOK
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(rep.status)
		_, _ = w.Write([]byte(rep.body))
	}))
	t.Cleanup(srv.Close)
	cfg := DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Timeout = 2 * time.Second
	return NewFrankfurter(cfg), &paths
}

func realReplies(t testing.TB) map[string]reply {
	return map[string]reply{
		"/v1/latest":     {body: readTestdata(t, "latest.json")},
		"/v1/currencies": {body: readTestdata(t, "currencies.json")},
	}
}

func TestFrankfurterParsesTheRealPayloads(t *testing.T) {
	f, paths := providerServer(t, realReplies(t))
	q, err := f.Fetch(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if q.Date != "2026-12-16" {
		t.Errorf("date = %q", q.Date)
	}
	if len(q.Rates) != 29 || len(q.Names) != 30 {
		t.Errorf("%d rates, %d names, want 29 and 30", len(q.Rates), len(q.Names))
	}
	if _, listed := q.Rates["EUR"]; listed {
		t.Error("the base currency must not be listed in the rates")
	}
	// Rates arrive exact: 1.0704 is the decimal, not a float64 image.
	if got := q.Rates["USD"].Token(); got != "669/625" {
		t.Errorf("USD rate token = %q, want 669/625 (exactly 1.0704)", got)
	}
	if q.Names["EUR"] != "Euro" || q.Names["JPY"] != "Japanese Yen" {
		t.Errorf("names = %v", q.Names)
	}
	if len(*paths) != 2 || (*paths)[0] != "/v1/latest" || (*paths)[1] != "/v1/currencies" {
		t.Errorf("paths asked = %v", *paths)
	}
}

func TestFrankfurterToleratesAFailingNamesCall(t *testing.T) {
	replies := realReplies(t)
	replies["/v1/currencies"] = reply{status: 500, body: "oops"}
	f, _ := providerServer(t, replies)
	q, err := f.Fetch(context.Background())
	if err != nil {
		t.Fatalf("a names failure must not fail the fetch: %v", err)
	}
	if len(q.Names) != 0 || len(q.Rates) != 29 {
		t.Errorf("names %d, rates %d", len(q.Names), len(q.Rates))
	}
}

func TestFrankfurterRejectsBadPayloads(t *testing.T) {
	good := `{"base":"EUR","date":"2026-12-16","rates":{"USD":1.07}}`
	cases := []struct {
		name  string
		reply reply
	}{
		{"server error", reply{status: 500, body: good}},
		{"not found", reply{status: 404, body: good}},
		{"not json", reply{body: "<html>"}},
		{"empty body", reply{body: ""}},
		{"json array", reply{body: `[]`}},
		{"wrong base", reply{body: `{"base":"USD","date":"2026-12-16","rates":{"EUR":0.9}}`}},
		{"missing base", reply{body: `{"date":"2026-12-16","rates":{"USD":1.07}}`}},
		{"bad date", reply{body: `{"base":"EUR","date":"16/12/2026","rates":{"USD":1.07}}`}},
		{"missing date", reply{body: `{"base":"EUR","rates":{"USD":1.07}}`}},
		{"no rates", reply{body: `{"base":"EUR","date":"2026-12-16","rates":{}}`}},
		{"rates missing", reply{body: `{"base":"EUR","date":"2026-12-16"}`}},
		{"string rate", reply{body: `{"base":"EUR","date":"2026-12-16","rates":{"USD":"1.07"}}`}},
		{"null rate", reply{body: `{"base":"EUR","date":"2026-12-16","rates":{"USD":null}}`}},
		{"zero rate", reply{body: `{"base":"EUR","date":"2026-12-16","rates":{"USD":0}}`}},
		{"negative rate", reply{body: `{"base":"EUR","date":"2026-12-16","rates":{"USD":-1.07}}`}},
		{"nested rate", reply{body: `{"base":"EUR","date":"2026-12-16","rates":{"USD":{"v":1}}}`}},
		{"lower-case code", reply{body: `{"base":"EUR","date":"2026-12-16","rates":{"usd":1.07}}`}},
		{"long code", reply{body: `{"base":"EUR","date":"2026-12-16","rates":{"USDX":1.07}}`}},
		{"base listed in rates", reply{body: `{"base":"EUR","date":"2026-12-16","rates":{"EUR":1,"USD":1.07}}`}},
		{"absurd exponent", reply{body: `{"base":"EUR","date":"2026-12-16","rates":{"USD":1e999}}`}},
		{"second JSON object after the document", reply{body: good + `{"base":"EUR","date":"2026-12-16","rates":{"USD":9}}`}},
		{"second JSON object after whitespace", reply{body: good + "\n  " + good}},
		{"stray text after the document", reply{body: good + " garbage"}},
		{"stray punctuation after the document", reply{body: good + ","}},
		{"closing brace after the document", reply{body: good + "}"}},
		{"array after the document", reply{body: good + "[1]"}},
		{"null after the document", reply{body: good + " null"}},
		{"number after the document", reply{body: good + " 1"}},
		{"too large", reply{body: `{"base":"EUR","date":"2026-12-16","rates":{"USD":1.07},"pad":"` + strings.Repeat("x", maxBody) + `"}`}},
	}
	for _, c := range cases {
		f, _ := providerServer(t, map[string]reply{"/v1/latest": c.reply})
		if q, err := f.Fetch(context.Background()); err == nil {
			t.Errorf("%s: accepted %+v", c.name, q)
		}
	}
}

func TestFrankfurterAcceptsHarmlessVariations(t *testing.T) {
	// Unknown fields are ignored and an exponent form is still a number.
	body := `{"amount":1.0,"base":"EUR","date":"2026-12-16","extra":[1,2],"rates":{"USD":1.07,"XYZ":2.5e-1}}`
	f, _ := providerServer(t, map[string]reply{"/v1/latest": {body: body}})
	q, err := f.Fetch(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if q.Rates["XYZ"].Token() != "1/4" || q.Rates["USD"].Token() != "107/100" {
		t.Errorf("rates = %v %v", q.Rates["XYZ"], q.Rates["USD"])
	}
}

func TestFrankfurterAcceptsOnlyWhitespaceAfterTheDocument(t *testing.T) {
	good := `{"base":"EUR","date":"2026-12-16","rates":{"USD":1.07}}`
	for _, tail := range []string{"", "\n", "\r\n", "  \t\n  ", "\n\n\n"} {
		f, _ := providerServer(t, map[string]reply{"/v1/latest": {body: good + tail}})
		if _, err := f.Fetch(context.Background()); err != nil {
			t.Errorf("trailing whitespace %q rejected: %v", tail, err)
		}
	}
}

// The names call is optional, but a names response that is not one clean JSON
// document is treated like any other failed names call: no names, no failure.
func TestFrankfurterIgnoresNamesWithDataAfterTheDocument(t *testing.T) {
	replies := realReplies(t)
	replies["/v1/currencies"] = reply{body: readTestdata(t, "currencies.json") + `{"USD":"Other"}`}
	f, _ := providerServer(t, replies)
	q, err := f.Fetch(context.Background())
	if err != nil {
		t.Fatalf("a bad names document must not fail the fetch: %v", err)
	}
	if len(q.Names) != 0 || len(q.Rates) != 29 {
		t.Errorf("names %d, rates %d, want 0 and 29", len(q.Names), len(q.Rates))
	}
}

func TestFrankfurterCleansNames(t *testing.T) {
	replies := realReplies(t)
	replies["/v1/currencies"] = reply{body: `{"USD":"Dollar","eur":"lower","JPY":"","GBP":"` + strings.Repeat("n", maxNameLength+1) + `"}`}
	f, _ := providerServer(t, replies)
	q, err := f.Fetch(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(q.Names) != 1 || q.Names["USD"] != "Dollar" {
		t.Errorf("names = %v", q.Names)
	}
}

func TestFrankfurterTimesOutAndHonoursContext(t *testing.T) {
	replies := realReplies(t)
	replies["/v1/latest"] = reply{body: replies["/v1/latest"].body, delay: 300 * time.Millisecond}
	f, _ := providerServer(t, replies)
	f.client.Timeout = 50 * time.Millisecond
	if _, err := f.Fetch(context.Background()); err == nil {
		t.Error("a slow provider must time out")
	}

	f.client.Timeout = 2 * time.Second
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := f.Fetch(ctx); err == nil {
		t.Error("a cancelled context must fail the fetch")
	}
}

func TestFrankfurterUnreachableProvider(t *testing.T) {
	cfg := DefaultConfig()
	cfg.BaseURL = "http://127.0.0.1:1" // nothing listens on port 1
	cfg.Timeout = time.Second
	if _, err := NewFrankfurter(cfg).Fetch(context.Background()); err == nil {
		t.Error("an unreachable provider must fail")
	}
}
