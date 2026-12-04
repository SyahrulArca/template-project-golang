package midx

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"

	"go-template-shrl/internal/util/logger"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

const (
	HeaderXRequestID = "X-Request-ID"
	maxBodyLogSize   = 1 << 20 // 1MB
)

var sensitiveFields = map[string]bool{
	"password": true,
	"pin":      true,
	"token":    true,
	"secret":   true,
}

// captureBodyForLog copies a small text body for the log line and puts the full body back.
// Multipart is left untouched: a 1MB prefix is not a valid form, so a second image never parses.
func captureBodyForLog(req *http.Request) (string, bool) {
	if req == nil || req.Body == nil || req.ContentLength <= 0 {
		return "", false
	}
	if strings.HasPrefix(strings.ToLower(req.Header.Get("Content-Type")), "multipart/") {
		return "", false
	}
	raw, err := io.ReadAll(req.Body)
	_ = req.Body.Close()
	req.Body = io.NopCloser(bytes.NewReader(raw))
	if err != nil {
		return "", false
	}
	logged := raw
	if len(logged) > maxBodyLogSize {
		logged = logged[:maxBodyLogSize]
	}
	return string(logged), true
}

func sanitizeBody(body string) string {
	var data map[string]interface{}
	if err := json.Unmarshal([]byte(body), &data); err != nil {
		return body
	}

	for key := range data {
		if sensitiveFields[strings.ToLower(key)] {
			data[key] = "[PROTECTED]"
		}
	}

	sanitized, err := json.Marshal(data)
	if err != nil {
		return body
	}
	return string(sanitized)
}

func NextWithContext(next echo.HandlerFunc, c echo.Context, rid string) error {
	c.Response().Header().Set(HeaderXRequestID, rid)
	ctx := logger.SetRequestID(c.Request().Context(), rid)
	c.SetRequest(c.Request().WithContext(ctx))
	return next(c)
}

func RequestLogger() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			start := time.Now()

			rid := c.Request().Header.Get(HeaderXRequestID)
			if rid == "" {
				rid = uuid.New().String()
			}

			var body string
			req := c.Request()
			if logged, ok := captureBodyForLog(req); ok {
				body = logged
			}

			// Render the error now so the logged status is what the client actually receives.
			if err := NextWithContext(next, c, rid); err != nil {
				c.Error(err)
			}

			status := c.Response().Status
			fields := []zap.Field{
				zap.String("method", req.Method),
				zap.String("uri", req.RequestURI),
				zap.Int("status", status),
				zap.Duration("latency", time.Since(start)),
				zap.String("client_ip", c.RealIP()),
				zap.String("user_agent", req.UserAgent()),
			}
			if body != "" {
				fields = append(fields, zap.String("body", sanitizeBody(body)))
			}

			log := logger.WithCtx(c.Request().Context())
			switch {
			case status >= http.StatusInternalServerError:
				log.Error("request", fields...)
			case status >= http.StatusBadRequest:
				log.Warn("request", fields...)
			default:
				log.Info("request", fields...)
			}
			return nil
		}
	}
}
