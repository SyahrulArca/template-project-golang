package apperror

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
)

// FieldError is one rejected input key on an invalid_payload response.
type FieldError struct {
	Key     string `json:"key"`
	Message string `json:"message"`
}

// AppError is the shared application error with HTTP status + reason code.
type AppError struct {
	StatusCode int
	Message    string
	Reason     string
	Fields     []FieldError
}

func (e *AppError) Error() string {
	if e.Reason != "" {
		return fmt.Sprintf("%s (%s)", e.Message, e.Reason)
	}
	return e.Message
}

func New(status int, message, reason string) *AppError {
	return &AppError{StatusCode: status, Message: message, Reason: reason}
}

// WithCause copies the error and replaces Message with the underlying error text.
func (e *AppError) WithCause(err error) *AppError {
	if e == nil {
		return nil
	}
	cp := *e
	if err != nil && strings.TrimSpace(err.Error()) != "" {
		cp.Message = err.Error()
	}
	return &cp
}

// WithFields copies the error and attaches the rejected keys. The sentinel stays unchanged.
func (e *AppError) WithFields(fields ...FieldError) *AppError {
	if e == nil {
		return nil
	}
	cp := *e
	cp.Fields = append([]FieldError(nil), fields...)
	return &cp
}

func (e *AppError) Is(target error) bool {
	t, ok := target.(*AppError)
	if !ok || t == nil || e == nil {
		return false
	}
	return e.Reason != "" && e.Reason == t.Reason
}

func AsAppError(err error) (*AppError, bool) {
	var ae *AppError
	if errors.As(err, &ae) {
		return ae, true
	}
	return nil, false
}

var (
	ErrInternalServer = New(http.StatusInternalServerError, "Internal server error", "internal.server_error")
	ErrInvalidPayload = New(http.StatusBadRequest, "Invalid request payload", "request.invalid_payload")
	ErrNotFound       = New(http.StatusNotFound, "Resource not found", "resource.not_found")

	ErrAuthUnauthorized = New(http.StatusUnauthorized, "Unauthorized", "auth.unauthorized")
	ErrAuthForbidden    = New(http.StatusForbidden, "Forbidden", "auth.forbidden")
)
