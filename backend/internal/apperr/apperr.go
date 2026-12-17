// Package apperr defines the coded error type shared by every package.
//
// Domain packages create errors with New and know nothing about HTTP. The HTTP
// layer maps an error's Kind to a status once, so a new feature adds error
// codes without editing any central switch.
package apperr

import (
	"errors"
	"fmt"
)

// Kind classifies an error so the transport layer can choose a status.
type Kind int

// The kinds of failure the service distinguishes.
const (
	// KindInvalidInput means the request could not be understood as the
	// endpoint's schema (HTTP 400).
	KindInvalidInput Kind = iota + 1
	// KindUnprocessable means the request was well formed but cannot be
	// computed (HTTP 422).
	KindUnprocessable
	// KindUnavailable means required upstream data is unavailable (HTTP 503).
	KindUnavailable
	// KindNotFound is an unknown API path (HTTP 404).
	KindNotFound
	// KindMethodNotAllowed is a wrong HTTP method (HTTP 405).
	KindMethodNotAllowed
	// KindUnsupportedMedia is a non-JSON content type (HTTP 415).
	KindUnsupportedMedia
	// KindPayloadTooLarge is a body over the size limit (HTTP 413).
	KindPayloadTooLarge
	// KindInternal is an unexpected failure (HTTP 500).
	KindInternal
)

// Codes shared by the foundation and by every mode. Features add their own
// codes with New and need not list them here.
const (
	CodeInvalidRequest       = "INVALID_REQUEST"
	CodeInvalidOperand       = "INVALID_OPERAND"
	CodeInvalidAngleUnit     = "INVALID_ANGLE_UNIT"
	CodeUnsupportedMedia     = "UNSUPPORTED_MEDIA_TYPE"
	CodePayloadTooLarge      = "PAYLOAD_TOO_LARGE"
	CodeMethodNotAllowed     = "METHOD_NOT_ALLOWED"
	CodeNotFound             = "NOT_FOUND"
	CodeDivisionByZero       = "DIVISION_BY_ZERO"
	CodeDomainError          = "DOMAIN_ERROR"
	CodeOutOfRange           = "OUT_OF_RANGE"
	CodeSyntaxError          = "SYNTAX_ERROR"
	CodeUnknownIdentifier    = "UNKNOWN_IDENTIFIER"
	CodeExpressionTooComplex = "EXPRESSION_TOO_COMPLEX"
	CodeInternal             = "INTERNAL"
)

// Error is a failure with a stable code and a message that is safe to show to
// users. Position, when set, is a zero-based offset in Unicode code points
// into the expression that caused the failure.
type Error struct {
	Kind     Kind
	Code     string
	Message  string
	position int
	hasPos   bool
}

// New returns an error of the given kind, code and user-safe message.
func New(kind Kind, code, message string) *Error {
	return &Error{Kind: kind, Code: code, Message: message}
}

// Newf is New with a formatted message.
func Newf(kind Kind, code, format string, args ...any) *Error {
	return New(kind, code, fmt.Sprintf(format, args...))
}

// WithPosition returns a copy of e that carries an expression position.
func (e *Error) WithPosition(pos int) *Error {
	c := *e
	c.position = pos
	c.hasPos = true
	return &c
}

// Position reports the expression position, if the error has one.
func (e *Error) Position() (int, bool) {
	return e.position, e.hasPos
}

// Error implements the error interface.
func (e *Error) Error() string {
	return e.Code + ": " + e.Message
}

// As extracts an *Error from err, searching wrapped errors.
func As(err error) (*Error, bool) {
	var e *Error
	if errors.As(err, &e) {
		return e, true
	}
	return nil, false
}
