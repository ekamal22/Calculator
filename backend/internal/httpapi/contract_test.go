package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// fixtureBuilder returns the handler that serves one contract case. state is
// the optional "state" of the case (for example "fresh", "stale" or
// "unavailable" for endpoints that depend on outside data) and is empty for
// fixtures with a single condition. A builder is called once per distinct
// state in a fixture file.
type fixtureBuilder func(t *testing.T, state string) http.Handler

// fixtureBuilders maps a contract file name to its builder. Every file in
// contract/ must have an entry, so a new fixture cannot be skipped by accident.
// A feature adds its own files from its own _test.go file with registerFixture
// in an init function, so adding a feature never edits this file.
var fixtureBuilders = map[string]fixtureBuilder{}

func registerFixture(file string, build fixtureBuilder) {
	if _, dup := fixtureBuilders[file]; dup {
		panic("contract fixture registered twice: " + file)
	}
	fixtureBuilders[file] = build
}

func init() {
	core := func(t *testing.T, _ string) http.Handler { return newTestHandler(t) }
	registerFixture("health.json", core)
	registerFixture("evaluate.json", core)
}

// missingBuilders lists the fixture files that have no registered builder.
func missingBuilders(files []string, builders map[string]fixtureBuilder) []string {
	var missing []string
	for _, file := range files {
		if _, ok := builders[filepath.Base(file)]; !ok {
			missing = append(missing, filepath.Base(file))
		}
	}
	sort.Strings(missing)
	return missing
}

type fixtureFile struct {
	Method string `json:"method"`
	Path   string `json:"path"`
	Cases  []struct {
		Name     string          `json:"name"`
		State    string          `json:"state"`
		Request  json.RawMessage `json:"request"`
		Status   int             `json:"status"`
		Response json.RawMessage `json:"response"`
	} `json:"cases"`
}

// replayFixtures replays every fixture in dir through the handler its builder
// returns and checks status, body and content type.
func replayFixtures(t *testing.T, dir string, builders map[string]fixtureBuilder) {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no contract fixtures found in %s: %v", dir, err)
	}
	if missing := missingBuilders(files, builders); len(missing) > 0 {
		t.Fatalf("contract fixtures without a registered handler: %s (call registerFixture from the feature's test file)",
			strings.Join(missing, ", "))
	}
	for _, file := range files {
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		var fx fixtureFile
		if err := json.Unmarshal(raw, &fx); err != nil {
			t.Fatalf("%s: %v", file, err)
		}
		if len(fx.Cases) == 0 {
			t.Errorf("%s has no cases", file)
		}
		build := builders[filepath.Base(file)]
		handlers := map[string]http.Handler{}
		for _, c := range fx.Cases {
			h, ok := handlers[c.State]
			if !ok {
				h = build(t, c.State)
				handlers[c.State] = h
			}
			t.Run(filepath.Base(file)+"/"+c.Name, func(t *testing.T) {
				var rec *httptest.ResponseRecorder
				if fx.Method == http.MethodGet {
					rec = do(h, fx.Method, fx.Path, "", "")
				} else {
					rec = postJSON(h, fx.Path, string(c.Request))
				}
				if rec.Code != c.Status {
					t.Fatalf("status = %d, want %d (%s)", rec.Code, c.Status, rec.Body.String())
				}
				var got, want any
				if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
					t.Fatalf("response is not JSON: %v", err)
				}
				if err := json.Unmarshal(c.Response, &want); err != nil {
					t.Fatal(err)
				}
				gb, _ := json.Marshal(got)
				wb, _ := json.Marshal(want)
				if !bytes.Equal(gb, wb) {
					t.Errorf("response = %s\nwant      %s", gb, wb)
				}
				if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
					t.Errorf("Content-Type = %q", ct)
				}
			})
		}
	}
}

// Every shared fixture in contract/ replays through the real router.
func TestContractFixtures(t *testing.T) {
	replayFixtures(t, "../../../contract", fixtureBuilders)
}

func TestMissingBuildersAreReported(t *testing.T) {
	builders := map[string]fixtureBuilder{"a.json": nil}
	got := missingBuilders([]string{"x/a.json", "x/b.json", "x/c.json"}, builders)
	if len(got) != 2 || got[0] != "b.json" || got[1] != "c.json" {
		t.Errorf("missing = %v", got)
	}
	if got := missingBuilders([]string{"x/a.json"}, builders); len(got) != 0 {
		t.Errorf("missing = %v, want none", got)
	}
}

func TestRegisterFixtureRejectsDuplicates(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("registering evaluate.json twice should panic")
		}
	}()
	registerFixture("evaluate.json", nil)
}

// A fixture may carry cases for several server states; the builder is asked
// once per state and each case is served by the handler of its own state.
func TestReplayBuildsOneHandlerPerState(t *testing.T) {
	dir := t.TempDir()
	fixture := `{
	  "description": "states", "method": "GET", "path": "/probe",
	  "cases": [
	    {"name": "plain", "status": 200, "response": {"state": ""}},
	    {"name": "fresh", "state": "fresh", "status": 200, "response": {"state": "fresh"}},
	    {"name": "fresh again", "state": "fresh", "status": 200, "response": {"state": "fresh"}},
	    {"name": "down", "state": "down", "status": 503, "response": {"state": "down"}}
	  ]
	}`
	if err := os.WriteFile(filepath.Join(dir, "probe.json"), []byte(fixture), 0o600); err != nil {
		t.Fatal(err)
	}
	built := map[string]int{}
	builders := map[string]fixtureBuilder{
		"probe.json": func(_ *testing.T, state string) http.Handler {
			built[state]++
			status := http.StatusOK
			if state == "down" {
				status = http.StatusServiceUnavailable
			}
			return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(status)
				_ = json.NewEncoder(w).Encode(map[string]string{"state": state})
			})
		},
	}
	replayFixtures(t, dir, builders)
	for _, state := range []string{"", "fresh", "down"} {
		if built[state] != 1 {
			t.Errorf("builder called %d times for state %q, want 1", built[state], state)
		}
	}
}
