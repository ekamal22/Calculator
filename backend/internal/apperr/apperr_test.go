package apperr

import (
	"errors"
	"fmt"
	"testing"
)

func TestNewAndError(t *testing.T) {
	e := New(KindInvalidInput, CodeSyntaxError, "bad")
	if e.Kind != KindInvalidInput || e.Code != CodeSyntaxError || e.Message != "bad" {
		t.Fatalf("unexpected %+v", e)
	}
	if got := e.Error(); got != "SYNTAX_ERROR: bad" {
		t.Errorf("Error() = %q", got)
	}
	if _, ok := e.Position(); ok {
		t.Error("a new error must not have a position")
	}
}

func TestNewf(t *testing.T) {
	e := Newf(KindUnprocessable, CodeDomainError, "%s of %d", "root", -4)
	if e.Message != "root of -4" {
		t.Errorf("Message = %q", e.Message)
	}
}

func TestWithPositionCopies(t *testing.T) {
	base := New(KindInvalidInput, CodeSyntaxError, "bad")
	at := base.WithPosition(0)
	if pos, ok := at.Position(); !ok || pos != 0 {
		t.Errorf("position = %d, %v; want 0, true (zero is a real position)", pos, ok)
	}
	if _, ok := base.Position(); ok {
		t.Error("WithPosition must not modify the receiver")
	}
	if at == base {
		t.Error("WithPosition must return a copy")
	}
}

func TestAs(t *testing.T) {
	e := New(KindNotFound, CodeNotFound, "x")
	wrapped := fmt.Errorf("context: %w", e)
	got, ok := As(wrapped)
	if !ok || got != e {
		t.Errorf("As did not find the wrapped error: %v, %v", got, ok)
	}
	if _, ok := As(errors.New("plain")); ok {
		t.Error("As matched a plain error")
	}
	if _, ok := As(nil); ok {
		t.Error("As matched nil")
	}
}

func TestKindsAreDistinct(t *testing.T) {
	kinds := []Kind{KindInvalidInput, KindUnprocessable, KindUnavailable, KindNotFound,
		KindMethodNotAllowed, KindUnsupportedMedia, KindPayloadTooLarge, KindInternal}
	seen := map[Kind]bool{}
	for _, k := range kinds {
		if k == 0 || seen[k] {
			t.Errorf("kind %d is zero or repeated", k)
		}
		seen[k] = true
	}
}
