package httpapi

import (
	"net/http"

	"github.com/ekamal22/Calculator/backend/internal/apperr"
)

// statusFor maps an error kind to an HTTP status. It is the only place the
// mapping exists, so a feature adds error codes without touching it.
//
// 400 means "I could not read your request"; 422 means "I read it and it
// cannot be computed" (design decision D11).
func statusFor(k apperr.Kind) int {
	switch k {
	case apperr.KindInvalidInput:
		return http.StatusBadRequest
	case apperr.KindUnprocessable:
		return http.StatusUnprocessableEntity
	case apperr.KindUnavailable:
		return http.StatusServiceUnavailable
	case apperr.KindNotFound:
		return http.StatusNotFound
	case apperr.KindMethodNotAllowed:
		return http.StatusMethodNotAllowed
	case apperr.KindUnsupportedMedia:
		return http.StatusUnsupportedMediaType
	case apperr.KindPayloadTooLarge:
		return http.StatusRequestEntityTooLarge
	default:
		return http.StatusInternalServerError
	}
}

// errorBody is the one error envelope every endpoint uses.
type errorBody struct {
	Error errorDetail `json:"error"`
}

type errorDetail struct {
	Code     string `json:"code"`
	Message  string `json:"message"`
	Position *int   `json:"position,omitempty"`
}

// writeError sends err in the error envelope. Anything that is not an
// *apperr.Error is reported as INTERNAL without its details.
func writeError(w http.ResponseWriter, err error) {
	e, ok := apperr.As(err)
	if !ok {
		e = apperr.New(apperr.KindInternal, apperr.CodeInternal, "Something went wrong on the server")
	}
	if e.Kind == apperr.KindInternal {
		e = apperr.New(apperr.KindInternal, apperr.CodeInternal, "Something went wrong on the server")
	}
	detail := errorDetail{Code: e.Code, Message: e.Message}
	if pos, has := e.Position(); has {
		detail.Position = &pos
	}
	writeJSON(w, statusFor(e.Kind), errorBody{Error: detail})
}
