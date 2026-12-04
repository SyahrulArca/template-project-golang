package apperror

import (
	"errors"
	"testing"
)

func TestWithCauseKeepsReason(t *testing.T) {
	err := ErrInternalServer.WithCause(errors.New("Unknown column 'foo'"))
	if err.StatusCode != 500 || err.Reason != "internal.server_error" || err.Message != "Unknown column 'foo'" {
		t.Fatalf("%+v", err)
	}
	if !errors.Is(err, ErrInternalServer) {
		t.Fatal("reason")
	}
}
