package httpapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strings"

	"github.com/ekamal22/Calculator/backend/internal/apperr"
)

// MaxBodyBytes is the largest request body accepted (16 KiB).
const MaxBodyBytes = 16 << 10

// writeJSON sends v as the response body. Calculation and error responses are
// never cached.
func writeJSON(w http.ResponseWriter, status int, v any) {
	body, err := json.Marshal(v)
	if err != nil {
		status = http.StatusInternalServerError
		body = []byte(`{"error":{"code":"INTERNAL","message":"Something went wrong on the server"}}`)
	}
	h := w.Header()
	h.Set("Content-Type", "application/json; charset=utf-8")
	h.Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_, _ = w.Write(append(body, '\n'))
}

// DecodeJSON reads the request body into dst strictly: the content type must be
// JSON, the body at most 16 KiB, unknown fields are rejected and nothing may
// follow the JSON value. Every failure is an *apperr.Error with a specific code.
func DecodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mt != "application/json" {
		return apperr.New(apperr.KindUnsupportedMedia, apperr.CodeUnsupportedMedia,
			"Content-Type must be application/json")
	}

	r.Body = http.MaxBytesReader(w, r.Body, MaxBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return decodeError(err)
	}
	if _, err := dec.Token(); err != io.EOF {
		if err != nil {
			if tooLarge(err) {
				return errTooLarge()
			}
		}
		return invalidRequest("Request body must contain a single JSON object")
	}
	return nil
}

func invalidRequest(message string) *apperr.Error {
	return apperr.New(apperr.KindInvalidInput, apperr.CodeInvalidRequest, message)
}

func errTooLarge() *apperr.Error {
	return apperr.New(apperr.KindPayloadTooLarge, apperr.CodePayloadTooLarge,
		"Request body is too large (limit 16 KiB)")
}

func tooLarge(err error) bool {
	var mbe *http.MaxBytesError
	return errors.As(err, &mbe)
}

// decodeError turns a decoder failure into a user-safe error that does not
// expose Go type names.
func decodeError(err error) *apperr.Error {
	var typeErr *json.UnmarshalTypeError
	var syntaxErr *json.SyntaxError
	switch {
	case tooLarge(err):
		return errTooLarge()
	case errors.Is(err, io.EOF):
		return invalidRequest("Request body is required")
	case errors.Is(err, io.ErrUnexpectedEOF), errors.As(err, &syntaxErr):
		return invalidRequest("Request body is not valid JSON")
	case errors.As(err, &typeErr):
		if typeErr.Field != "" {
			return invalidRequest("Field \"" + typeErr.Field + "\" has the wrong type")
		}
		return invalidRequest("Request body must be a JSON object")
	}
	if rest, ok := strings.CutPrefix(err.Error(), "json: unknown field "); ok {
		return invalidRequest("Unknown field " + rest)
	}
	var appErr *apperr.Error
	if errors.As(err, &appErr) {
		return appErr
	}
	return invalidRequest("Request body is not valid")
}

// NumberInput is a numeric request field. It accepts a JSON string (a decimal
// or an exact fraction, recommended) or a JSON number, and keeps the original
// text so decimal digits are never routed through a float.
type NumberInput string

// UnmarshalJSON implements json.Unmarshaler.
func (n *NumberInput) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	if len(data) == 0 {
		return invalidRequest("A number is required")
	}
	switch c := data[0]; {
	case c == '"':
		var s string
		if err := json.Unmarshal(data, &s); err != nil {
			return invalidRequest("A number is required")
		}
		*n = NumberInput(s)
	case c == '-' || (c >= '0' && c <= '9'):
		*n = NumberInput(data)
	default:
		return invalidRequest("A number must be a string or a JSON number")
	}
	return nil
}

// String returns the number as text, ready for calc.Parse.
func (n NumberInput) String() string { return string(n) }
