package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"go-template-shrl/internal/shared/apperror"

	"github.com/labstack/echo/v4"
)

func TestOK_envelope(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	if err := OK(c, map[string]string{"ok": "1"}); err != nil {
		t.Fatal(err)
	}

	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["success"] != true {
		t.Fatalf("success: got %v", body["success"])
	}
	if _, ok := body["timestamp"].(string); !ok {
		t.Fatal("timestamp missing")
	}
	if _, ok := body["data"].(map[string]any); !ok {
		t.Fatal("data missing")
	}
}

func TestHandleError_debugFieldOnlyWhenDebugOn(t *testing.T) {
	defer func(prev bool) { Debug = prev }(Debug)
	for _, on := range []bool{false, true} {
		Debug = on
		e := echo.New()
		rec := httptest.NewRecorder()
		c := e.NewContext(httptest.NewRequest(http.MethodGet, "/x", nil), rec)

		if err := HandleError(c, errors.New("dial tcp: connection refused")); err != nil {
			t.Fatal(err)
		}
		var body struct {
			Message string     `json:"message"`
			Debug   *DebugInfo `json:"debug"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if body.Message != "Internal server error" {
			t.Fatalf("debug=%v: raw error leaked into message: %q", on, body.Message)
		}
		if on != (body.Debug != nil) || (on && body.Debug.Error != "dial tcp: connection refused") {
			t.Fatalf("debug=%v: got %+v", on, body.Debug)
		}
	}
}

func TestHandleError_invalidPayloadIncludesFieldErrors(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/foo", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	err := apperror.ErrInvalidPayload.WithFields(apperror.FieldError{Key: "age", Message: "harus bilangan lebih dari 0"})
	if err2 := HandleError(c, err); err2 != nil {
		t.Fatal(err2)
	}
	var body struct {
		StatusCode int    `json:"status_code"`
		Reason     string `json:"reason"`
		Errors     []struct {
			Key string `json:"key"`
		} `json:"errors"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.StatusCode != 400 || body.Reason != "request.invalid_payload" || len(body.Errors) != 1 || body.Errors[0].Key != "age" {
		t.Fatalf("%+v", body)
	}
}
