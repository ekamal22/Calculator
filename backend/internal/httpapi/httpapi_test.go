package httpapi

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ekamal22/Calculator/backend/internal/apperr"
	"github.com/ekamal22/Calculator/backend/internal/calc"
	"github.com/ekamal22/Calculator/backend/internal/expr"
)

func newTestHandler(t *testing.T, extra ...Feature) http.Handler {
	t.Helper()
	return NewHandler(Options{Features: append([]Feature{NewEvaluate()}, extra...)})
}

func do(h http.Handler, method, path, contentType, body string) *httptest.ResponseRecorder {
	var rd io.Reader
	if body != "" {
		rd = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, rd)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func postJSON(h http.Handler, path, body string) *httptest.ResponseRecorder {
	return do(h, http.MethodPost, path, "application/json", body)
}

type errEnvelope struct {
	Error struct {
		Code     string `json:"code"`
		Message  string `json:"message"`
		Position *int   `json:"position"`
	} `json:"error"`
}

func decodeErr(t *testing.T, rec *httptest.ResponseRecorder) errEnvelope {
	t.Helper()
	var e errEnvelope
	if err := json.Unmarshal(rec.Body.Bytes(), &e); err != nil {
		t.Fatalf("not an error envelope: %q (%v)", rec.Body.String(), err)
	}
	return e
}

// Every exact token the API returns is accepted again as input and continues
// the calculation without any loss.
func TestExactTokenRoundTripThroughTheAPI(t *testing.T) {
	h := newTestHandler(t)
	first := postJSON(h, "/api/v1/evaluate", `{"expression":"1/3"}`)
	var r1 struct{ Result, Exact string }
	if err := json.Unmarshal(first.Body.Bytes(), &r1); err != nil {
		t.Fatal(err)
	}
	if r1.Result != "0.333333333333333" || r1.Exact != "1/3" {
		t.Fatalf("first = %+v", r1)
	}
	body, _ := json.Marshal(map[string]string{"expression": "ans*3", "ans": r1.Exact})
	second := postJSON(h, "/api/v1/evaluate", string(body))
	var r2 struct{ Result, Exact string }
	_ = json.Unmarshal(second.Body.Bytes(), &r2)
	if r2.Result != "1" || r2.Exact != "1" {
		t.Errorf("1/3 then ans*3 = %+v, want 1", r2)
	}
	// The display string must not be what continues a calculation.
	body, _ = json.Marshal(map[string]string{"expression": "ans*3", "ans": r1.Result})
	wrong := postJSON(h, "/api/v1/evaluate", string(body))
	var r3 struct{ Result string }
	_ = json.Unmarshal(wrong.Body.Bytes(), &r3)
	if r3.Result == "1" {
		t.Errorf("feeding the rounded display back should not give exactly 1")
	}
}

// Results touched by the precision guard still round trip through the API.
func TestGuardedTokensRoundTripThroughTheAPI(t *testing.T) {
	h := newTestHandler(t)
	for _, expression := range []string{
		"7/3^300", "(7/3)^300", "170!", "1.5e300/7", "(1/7)^100*1e-200", "123456789^30", "(1e-300)/3",
		"sqrt(2)*1e300", "2^1000/3",
	} {
		rec := postJSON(h, "/api/v1/evaluate", `{"expression":"`+expression+`"}`)
		if rec.Code != http.StatusOK {
			t.Errorf("%s: status %d %s", expression, rec.Code, rec.Body.String())
			continue
		}
		var out struct{ Exact string }
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
		if len(out.Exact) > calc.MaxTokenLength {
			t.Errorf("%s: token has %d characters", expression, len(out.Exact))
		}
		body, _ := json.Marshal(map[string]string{"expression": "ans", "ans": out.Exact})
		back := postJSON(h, "/api/v1/evaluate", string(body))
		var again struct{ Exact string }
		_ = json.Unmarshal(back.Body.Bytes(), &again)
		if back.Code != http.StatusOK || again.Exact != out.Exact {
			t.Errorf("%s: token %.50s... came back as %q (status %d)", expression, out.Exact, again.Exact, back.Code)
		}
	}
}

func TestHealth(t *testing.T) {
	h := newTestHandler(t)
	rec := do(h, http.MethodGet, "/api/v1/health", "", "")
	if rec.Code != 200 || strings.TrimSpace(rec.Body.String()) != `{"status":"ok"}` {
		t.Errorf("health = %d %q", rec.Code, rec.Body.String())
	}
	if head := do(h, http.MethodHead, "/api/v1/health", "", ""); head.Code != 200 {
		t.Errorf("HEAD health = %d", head.Code)
	}
}

func TestStrictDecoding(t *testing.T) {
	h := newTestHandler(t)
	cases := []struct {
		name, contentType, body string
		status                  int
		code                    string
	}{
		{"malformed JSON", "application/json", `{"expression":`, 400, "INVALID_REQUEST"},
		{"not JSON at all", "application/json", `hello`, 400, "INVALID_REQUEST"},
		{"empty body", "application/json", ``, 400, "INVALID_REQUEST"},
		{"array body", "application/json", `[1]`, 400, "INVALID_REQUEST"},
		{"null body", "application/json", `null`, 400, "INVALID_REQUEST"},
		{"missing expression", "application/json", `{}`, 400, "INVALID_REQUEST"},
		{"null expression", "application/json", `{"expression":null}`, 400, "INVALID_REQUEST"},
		{"unknown field", "application/json", `{"expression":"1","x":2}`, 400, "INVALID_REQUEST"},
		{"wrong expression type", "application/json", `{"expression":1}`, 400, "INVALID_REQUEST"},
		{"wrong angle type", "application/json", `{"expression":"1","angleUnit":1}`, 400, "INVALID_REQUEST"},
		{"ans of wrong type", "application/json", `{"expression":"1","ans":true}`, 400, "INVALID_REQUEST"},
		{"ans object", "application/json", `{"expression":"1","ans":{}}`, 400, "INVALID_REQUEST"},
		{"trailing object", "application/json", `{"expression":"1"}{"expression":"2"}`, 400, "INVALID_REQUEST"},
		{"trailing garbage", "application/json", `{"expression":"1"} x`, 400, "INVALID_REQUEST"},
		{"angle unit empty", "application/json", `{"expression":"1","angleUnit":""}`, 400, "INVALID_ANGLE_UNIT"},
		{"angle unit case", "application/json", `{"expression":"1","angleUnit":"Degrees"}`, 400, "INVALID_ANGLE_UNIT"},
		{"ans not numeric", "application/json", `{"expression":"1","ans":"abc"}`, 400, "INVALID_OPERAND"},
		{"ans NaN", "application/json", `{"expression":"1","ans":"NaN"}`, 400, "INVALID_OPERAND"},
		{"ans out of range", "application/json", `{"expression":"1","ans":"1e500"}`, 400, "INVALID_OPERAND"},
		{"ans empty", "application/json", `{"expression":"1","ans":""}`, 400, "INVALID_OPERAND"},
		{"ans spaces", "application/json", `{"expression":"1","ans":" 1 "}`, 400, "INVALID_OPERAND"},
		{"ans zero denominator", "application/json", `{"expression":"1","ans":"1/0"}`, 400, "INVALID_OPERAND"},
		{"wrong media type", "text/plain", `{"expression":"1"}`, 415, "UNSUPPORTED_MEDIA_TYPE"},
		{"no media type", "", `{"expression":"1"}`, 415, "UNSUPPORTED_MEDIA_TYPE"},
		{"form media type", "application/x-www-form-urlencoded", `expression=1`, 415, "UNSUPPORTED_MEDIA_TYPE"},
		{"too large", "application/json", `{"expression":"` + strings.Repeat("1", MaxBodyBytes) + `"}`, 413, "PAYLOAD_TOO_LARGE"},
		{"too large trailing", "application/json", `{"expression":"1"}` + strings.Repeat(" ", MaxBodyBytes) + "x", 413, "PAYLOAD_TOO_LARGE"},
		{"expression too long", "application/json", `{"expression":"` + strings.Repeat("1", 513) + `"}`, 422, "EXPRESSION_TOO_COMPLEX"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := do(h, http.MethodPost, "/api/v1/evaluate", tc.contentType, tc.body)
			if rec.Code != tc.status {
				t.Fatalf("status = %d, want %d (%s)", rec.Code, tc.status, rec.Body.String())
			}
			e := decodeErr(t, rec)
			if e.Error.Code != tc.code || e.Error.Message == "" {
				t.Errorf("error = %+v, want code %s with a message", e.Error, tc.code)
			}
			if strings.Contains(rec.Body.String(), "json:") || strings.Contains(rec.Body.String(), "main.") {
				t.Errorf("response leaks internals: %s", rec.Body.String())
			}
		})
	}
}

func TestAcceptedBodyForms(t *testing.T) {
	h := newTestHandler(t)
	cases := []struct{ name, contentType, body, wantResult string }{
		{"charset parameter", "application/json; charset=utf-8", `{"expression":"1+1"}`, "2"},
		{"upper case type", "Application/JSON", `{"expression":"1+1"}`, "2"},
		{"ans as number", "application/json", `{"expression":"ans","ans":0.5}`, "0.5"},
		{"ans as negative number", "application/json", `{"expression":"ans","ans":-2}`, "-2"},
		{"ans as exponent number", "application/json", `{"expression":"ans","ans":1e3}`, "1000"},
		{"ans as fraction", "application/json", `{"expression":"ans","ans":"-3/4"}`, "-0.75"},
		{"radians", "application/json", `{"expression":"sin(pi)","angleUnit":"radians"}`, "0"},
		{"null ans is absent", "application/json", `{"expression":"ans+1","ans":null}`, "1"},
		{"null angle unit is absent", "application/json", `{"expression":"1","angleUnit":null}`, "1"},
		{"trailing whitespace", "application/json", "{\"expression\":\"1\"}\n\n  ", "1"},
		{"unicode expression", "application/json", `{"expression":"2×π"}`, "6.28318530717959"},
		{"escaped unicode", "application/json", `{"expression":"2×π"}`, "6.28318530717959"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := do(h, http.MethodPost, "/api/v1/evaluate", tc.contentType, tc.body)
			if rec.Code != 200 {
				t.Fatalf("status = %d (%s)", rec.Code, rec.Body.String())
			}
			var out struct{ Result string }
			_ = json.Unmarshal(rec.Body.Bytes(), &out)
			if out.Result != tc.wantResult {
				t.Errorf("result = %q, want %q", out.Result, tc.wantResult)
			}
		})
	}
}

func TestRoutingErrorsUseTheEnvelope(t *testing.T) {
	h := newTestHandler(t)
	rec := do(h, http.MethodGet, "/api/v1/evaluate", "", "")
	if rec.Code != 405 || decodeErr(t, rec).Error.Code != "METHOD_NOT_ALLOWED" {
		t.Errorf("GET evaluate = %d %s", rec.Code, rec.Body.String())
	}
	if allow := rec.Header().Get("Allow"); allow != "POST" {
		t.Errorf("Allow = %q", allow)
	}
	rec = do(h, http.MethodDelete, "/api/v1/health", "", "")
	if rec.Code != 405 || rec.Header().Get("Allow") != "GET, HEAD" {
		t.Errorf("DELETE health = %d, Allow %q", rec.Code, rec.Header().Get("Allow"))
	}
	for _, p := range []string{"/api/v1/nothing", "/api/", "/api", "/api/v2/evaluate", "/api/v1/evaluate/"} {
		rec = do(h, http.MethodGet, p, "", "")
		if rec.Code != 404 || decodeErr(t, rec).Error.Code != "NOT_FOUND" {
			t.Errorf("GET %s = %d %s", p, rec.Code, rec.Body.String())
		}
	}
	rec = do(h, http.MethodGet, "/", "", "")
	if rec.Code != 404 {
		t.Errorf("GET / without static dir = %d", rec.Code)
	}
}

func TestHeaders(t *testing.T) {
	h := newTestHandler(t)
	rec := postJSON(h, "/api/v1/evaluate", `{"expression":"1"}`)
	for k, want := range map[string]string{
		"X-Content-Type-Options":  "nosniff",
		"Referrer-Policy":         "no-referrer",
		"Content-Security-Policy": contentSecurityPolicy,
		"Cache-Control":           "no-store",
	} {
		if got := rec.Header().Get(k); got != want {
			t.Errorf("%s = %q, want %q", k, got, want)
		}
	}
	if rec.Header().Get("X-Request-ID") == "" {
		t.Errorf("missing X-Request-ID")
	}
	// An error response carries the same headers.
	rec = postJSON(h, "/api/v1/evaluate", `{`)
	if rec.Header().Get("X-Content-Type-Options") != "nosniff" || rec.Header().Get("X-Request-ID") == "" {
		t.Errorf("error response lacks standard headers: %v", rec.Header())
	}
}

func TestRequestID(t *testing.T) {
	h := newTestHandler(t)
	send := func(id string) string {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
		if id != "" {
			req.Header.Set("X-Request-ID", id)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Header().Get("X-Request-ID")
	}
	if got := send("abc-123_X.y"); got != "abc-123_X.y" {
		t.Errorf("well-formed id not echoed: %q", got)
	}
	for _, bad := range []string{"has space", "a\"b", strings.Repeat("a", 65), "semi;colon"} {
		got := send(bad)
		if got == bad || got == "" || len(got) != 16 {
			t.Errorf("bad id %q: got %q", bad, got)
		}
	}
	a, b := send(""), send("")
	if a == "" || a == b {
		t.Errorf("generated ids must be unique: %q %q", a, b)
	}
}

type failingFeature struct{ handler HandlerFunc }

func (f failingFeature) Register(r *Router) { r.Handle(http.MethodGet, "/boom", f.handler) }

func TestPanicRecovery(t *testing.T) {
	var logs bytes.Buffer
	h := NewHandler(Options{
		Logger: slog.New(slog.NewTextHandler(&logs, nil)),
		Features: []Feature{failingFeature{func(http.ResponseWriter, *http.Request) error {
			panic("secret internal detail")
		}}},
	})
	rec := do(h, http.MethodGet, "/api/v1/boom", "", "")
	if rec.Code != 500 {
		t.Fatalf("status = %d", rec.Code)
	}
	e := decodeErr(t, rec)
	if e.Error.Code != "INTERNAL" || strings.Contains(rec.Body.String(), "secret") {
		t.Errorf("panic leaked or wrong envelope: %s", rec.Body.String())
	}
	if !strings.Contains(logs.String(), "secret internal detail") || !strings.Contains(logs.String(), "status=500") {
		t.Errorf("panic not logged with status 500: %s", logs.String())
	}
	// The server keeps working after a panic.
	if rec = do(h, http.MethodGet, "/api/v1/health", "", ""); rec.Code != 200 {
		t.Errorf("health after panic = %d", rec.Code)
	}
}

func TestUnexpectedErrorsAreHidden(t *testing.T) {
	var logs bytes.Buffer
	h := NewHandler(Options{
		Logger: slog.New(slog.NewTextHandler(&logs, nil)),
		Features: []Feature{failingFeature{func(http.ResponseWriter, *http.Request) error {
			return io.ErrClosedPipe
		}}},
	})
	rec := do(h, http.MethodGet, "/api/v1/boom", "", "")
	if rec.Code != 500 || decodeErr(t, rec).Error.Code != "INTERNAL" || strings.Contains(rec.Body.String(), "pipe") {
		t.Errorf("unexpected error response: %d %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(logs.String(), "closed pipe") {
		t.Errorf("error not logged: %s", logs.String())
	}
}

func TestAppErrorsMapToStatuses(t *testing.T) {
	cases := map[apperr.Kind]int{
		apperr.KindInvalidInput:     400,
		apperr.KindUnprocessable:    422,
		apperr.KindUnavailable:      503,
		apperr.KindNotFound:         404,
		apperr.KindMethodNotAllowed: 405,
		apperr.KindUnsupportedMedia: 415,
		apperr.KindPayloadTooLarge:  413,
		apperr.KindInternal:         500,
		apperr.Kind(99):             500,
	}
	for kind, want := range cases {
		h := NewHandler(Options{Features: []Feature{failingFeature{func(http.ResponseWriter, *http.Request) error {
			return apperr.New(kind, "X_CODE", "message").WithPosition(4)
		}}}})
		rec := do(h, http.MethodGet, "/api/v1/boom", "", "")
		if rec.Code != want {
			t.Errorf("kind %d: status %d, want %d", kind, rec.Code, want)
		}
		if kind != apperr.KindInternal && kind != apperr.Kind(99) {
			if e := decodeErr(t, rec); e.Error.Code != "X_CODE" || e.Error.Position == nil || *e.Error.Position != 4 {
				t.Errorf("kind %d: envelope %+v", kind, e)
			}
		}
	}
}

func TestAccessLogHasNoBodies(t *testing.T) {
	var logs bytes.Buffer
	h := NewHandler(Options{
		Logger:   slog.New(slog.NewTextHandler(&logs, nil)),
		Features: []Feature{NewEvaluate()},
	})
	rec := postJSON(h, "/api/v1/evaluate?secret=1", `{"expression":"4242424+1","ans":"7771234"}`)
	if rec.Code != 200 {
		t.Fatal(rec.Body.String())
	}
	out := logs.String()
	for _, want := range []string{"method=POST", "path=/api/v1/evaluate", "status=200", "duration_ms=", "request_id="} {
		if !strings.Contains(out, want) {
			t.Errorf("log lacks %q: %s", want, out)
		}
	}
	// The markers are long enough that they cannot occur by chance in the
	// timestamp or the random request id (a short one such as "777" can).
	for _, leak := range []string{"4242424", "7771234", "secret"} {
		if strings.Contains(out, leak) {
			t.Errorf("log leaks %q: %s", leak, out)
		}
	}
}

type stubEvaluator struct {
	got  expr.Options
	expr string
}

func (s *stubEvaluator) Evaluate(expression string, opts expr.Options) (calc.Number, error) {
	s.expr, s.got = expression, opts
	return calc.FromInt(42), nil
}

func TestEvaluatorIsInjectable(t *testing.T) {
	stub := &stubEvaluator{}
	h := NewHandler(Options{Features: []Feature{NewEvaluateWith(stub)}})
	rec := postJSON(h, "/api/v1/evaluate", `{"expression":"anything","angleUnit":"radians","ans":"2/3"}`)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"result":"42"`) {
		t.Fatalf("response: %d %s", rec.Code, rec.Body.String())
	}
	if stub.expr != "anything" || stub.got.Unit != calc.Radians || stub.got.Ans.Token() != "2/3" {
		t.Errorf("evaluator got %q %+v", stub.expr, stub.got)
	}
}

func TestStaticServing(t *testing.T) {
	dir := t.TempDir()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(os.MkdirAll(filepath.Join(dir, "assets"), 0o755))
	must(os.WriteFile(filepath.Join(dir, "index.html"), []byte("<html>app</html>"), 0o644))
	must(os.WriteFile(filepath.Join(dir, "assets", "app-abc123.js"), []byte("console.log(1)"), 0o644))
	must(os.WriteFile(filepath.Join(dir, "favicon.svg"), []byte("<svg/>"), 0o644))
	h := NewHandler(Options{StaticDir: dir, Features: []Feature{NewEvaluate()}})

	check := func(path string, status int, bodyHas, cache string) {
		t.Helper()
		rec := do(h, http.MethodGet, path, "", "")
		if rec.Code != status {
			t.Errorf("GET %s = %d, want %d", path, rec.Code, status)
			return
		}
		if bodyHas != "" && !strings.Contains(rec.Body.String(), bodyHas) {
			t.Errorf("GET %s body %q lacks %q", path, rec.Body.String(), bodyHas)
		}
		if cache != "" && rec.Header().Get("Cache-Control") != cache {
			t.Errorf("GET %s Cache-Control = %q, want %q", path, rec.Header().Get("Cache-Control"), cache)
		}
		if rec.Header().Get("Content-Security-Policy") == "" {
			t.Errorf("GET %s lacks a Content-Security-Policy", path)
		}
	}
	check("/", 200, "app", "no-cache")
	check("/index.html", 200, "app", "no-cache")
	check("/scientific", 200, "app", "no-cache") // single-page app fallback
	check("/some/deep/route", 200, "app", "no-cache")
	check("/assets/app-abc123.js", 200, "console.log", "public, max-age=31536000, immutable")
	check("/assets/missing.js", 404, "", "")
	check("/favicon.svg", 200, "<svg/>", "no-cache")
	check("/missing.png", 404, "", "")
	check("/../../etc/passwd", 200, "app", "no-cache") // cleaned to a route, never leaves the directory
	check("/api/v1/health", 200, `"status":"ok"`, "")
	check("/api/v1/unknown", 404, "NOT_FOUND", "")

	rec := do(h, http.MethodHead, "/", "", "")
	if rec.Code != 200 || rec.Body.Len() != 0 {
		t.Errorf("HEAD / = %d with %d body bytes", rec.Code, rec.Body.Len())
	}
	rec = do(h, http.MethodPost, "/", "application/json", "{}")
	if rec.Code != 405 || rec.Header().Get("Allow") != "GET, HEAD" {
		t.Errorf("POST / = %d, Allow %q", rec.Code, rec.Header().Get("Allow"))
	}
}

func TestNewServerTimeouts(t *testing.T) {
	srv := NewServer(":0", http.NotFoundHandler())
	if srv.ReadHeaderTimeout == 0 || srv.ReadTimeout == 0 || srv.WriteTimeout == 0 || srv.IdleTimeout == 0 {
		t.Errorf("server timeouts must all be set: %+v", srv)
	}
}

func TestNumberInput(t *testing.T) {
	var n NumberInput
	for in, want := range map[string]string{`"1/3"`: "1/3", `0.5`: "0.5", `-2`: "-2", `1e3`: "1e3", `"abc"`: "abc"} {
		if err := n.UnmarshalJSON([]byte(in)); err != nil || n.String() != want {
			t.Errorf("UnmarshalJSON(%s) = %q, %v; want %q", in, n, err, want)
		}
	}
	for _, in := range []string{``, `true`, `[]`, `{}`, `null`, `"\u"`} {
		if err := n.UnmarshalJSON([]byte(in)); err == nil {
			t.Errorf("UnmarshalJSON(%s) should fail", in)
		}
	}
}
