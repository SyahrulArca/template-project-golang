package midx

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"go-template-shrl/internal/util/logger"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

func TestRequestLogger_logsRealStatusAndLevel(t *testing.T) {
	core, logs := observer.New(zapcore.DebugLevel)
	logger.Log = zap.New(core)

	e := echo.New()
	e.Use(RequestLogger(), middleware.Recover())
	e.GET("/err", func(c echo.Context) error { return errors.New("db down") })
	e.GET("/panic", func(c echo.Context) error { panic("boom") })
	e.GET("/missing", func(c echo.Context) error { return echo.ErrNotFound })

	cases := []struct {
		path   string
		status int
		level  zapcore.Level
	}{
		{"/err", http.StatusInternalServerError, zapcore.ErrorLevel},
		{"/panic", http.StatusInternalServerError, zapcore.ErrorLevel},
		{"/missing", http.StatusNotFound, zapcore.WarnLevel},
	}
	for _, tc := range cases {
		e.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, tc.path, nil))
		entries := logs.FilterMessage("request").All()
		logs.TakeAll()
		if len(entries) != 1 {
			t.Fatalf("%s: want 1 request log, got %d", tc.path, len(entries))
		}
		got := entries[0]
		if got.Level != tc.level || got.ContextMap()["status"] != int64(tc.status) {
			t.Fatalf("%s: got level=%s status=%v", tc.path, got.Level, got.ContextMap()["status"])
		}
	}
}

func TestRequestLogger_leavesMultipartBodyIntact(t *testing.T) {
	logger.Log = zap.NewNop()
	payload := bytes.Repeat([]byte("a"), maxBodyLogSize+128)
	var seen int
	e := echo.New()
	e.POST("/up", func(c echo.Context) error {
		b, err := io.ReadAll(c.Request().Body)
		if err != nil {
			return err
		}
		seen = len(b)
		return c.NoContent(http.StatusOK)
	}, RequestLogger())

	req := httptest.NewRequest(http.MethodPost, "/up", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "multipart/form-data; boundary=abc")
	req.ContentLength = int64(len(payload))
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if seen != len(payload) {
		t.Fatalf("handler saw %d bytes, want %d", seen, len(payload))
	}
}

func TestRequestLogger_restoresJSONBodyPastLogLimit(t *testing.T) {
	logger.Log = zap.NewNop()
	payload := bytes.Repeat([]byte("b"), maxBodyLogSize+64)
	var seen int
	e := echo.New()
	e.POST("/up", func(c echo.Context) error {
		b, err := io.ReadAll(c.Request().Body)
		if err != nil {
			return err
		}
		seen = len(b)
		return c.NoContent(http.StatusOK)
	}, RequestLogger())

	req := httptest.NewRequest(http.MethodPost, "/up", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	req.ContentLength = int64(len(payload))
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if seen != len(payload) {
		t.Fatalf("handler saw %d bytes, want %d", seen, len(payload))
	}
}
