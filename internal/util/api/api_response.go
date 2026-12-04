package api

import (
	"errors"
	"net/http"

	"go-template-shrl/infras"
	"go-template-shrl/internal/shared/apperror"
	"go-template-shrl/internal/util/logger"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

// Debug adds the "debug" object to error responses. Set once at startup; never true in production.
var Debug bool

type DebugInfo struct {
	Error     string `json:"error"`
	RequestID string `json:"request_id,omitempty"`
}

type SuccessResponse struct {
	Success   bool        `json:"success"`
	Data      interface{} `json:"data,omitempty"`
	Timestamp string      `json:"timestamp"`
}

type ErrorResponse struct {
	Success    bool                  `json:"success"`
	StatusCode int                   `json:"status_code"`
	Message    string                `json:"message"`
	Reason     string                `json:"reason,omitempty"`
	Errors     []apperror.FieldError `json:"errors,omitempty"`
	Details    map[string]any        `json:"details,omitempty"`
	Path       string                `json:"path"`
	Timestamp  string                `json:"timestamp"`
	Debug      *DebugInfo            `json:"debug,omitempty"`
}

func OK(c echo.Context, data interface{}) error {
	return c.JSON(http.StatusOK, SuccessResponse{
		Success:   true,
		Data:      data,
		Timestamp: infras.FormatWIB(infras.NowWIB()),
	})
}

// OKNull returns 200 with the data key present and null.
func OKNull(c echo.Context) error {
	return c.JSON(http.StatusOK, struct {
		Success   bool        `json:"success"`
		Data      interface{} `json:"data"`
		Timestamp string      `json:"timestamp"`
	}{
		Success:   true,
		Data:      nil,
		Timestamp: infras.FormatWIB(infras.NowWIB()),
	})
}

func Created(c echo.Context, data interface{}) error {
	return c.JSON(http.StatusCreated, SuccessResponse{
		Success:   true,
		Data:      data,
		Timestamp: infras.FormatWIB(infras.NowWIB()),
	})
}

func FailStatus(c echo.Context, status int, message, reason string) error {
	return FailWithDetails(c, status, message, reason, nil)
}

func FailWithDetails(c echo.Context, status int, message, reason string, details map[string]any) error {
	return fail(c, status, message, reason, nil, details, nil)
}

func fail(c echo.Context, status int, message, reason string, fields []apperror.FieldError, details map[string]any, cause error) error {
	body := ErrorResponse{
		Success:    false,
		StatusCode: status,
		Message:    message,
		Reason:     reason,
		Errors:     fields,
		Details:    details,
		Path:       c.Request().URL.Path,
		Timestamp:  infras.FormatWIB(infras.NowWIB()),
	}
	if status >= http.StatusInternalServerError && cause != nil {
		logger.WithCtx(c.Request().Context()).Error("request failed", zap.Error(cause), zap.String("reason", reason))
	}
	if Debug && cause != nil {
		body.Debug = &DebugInfo{Error: cause.Error(), RequestID: logger.GetRequestID(c.Request().Context())}
	}
	return c.JSON(status, body)
}

// Fail maps shared AppError to the standard error envelope.
func Fail(c echo.Context, err *apperror.AppError) error {
	if err == nil {
		err = apperror.ErrInternalServer
	}
	return fail(c, err.StatusCode, err.Message, err.Reason, err.Fields, nil, err)
}

// HandleError maps any error to the envelope; non-AppError becomes 500 and its text only appears in debug mode.
func HandleError(c echo.Context, err error) error {
	appErr := apperror.ErrInternalServer
	var shared *apperror.AppError
	if errors.As(err, &shared) && shared != nil {
		appErr = shared
	}
	return fail(c, appErr.StatusCode, appErr.Message, appErr.Reason, appErr.Fields, nil, err)
}
