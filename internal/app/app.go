package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	_ "net/http/pprof"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	midx "go-template-shrl/internal/middleware"
	"go-template-shrl/internal/route"
	"go-template-shrl/internal/util/api"
	"go-template-shrl/internal/util/logger"
	"go-template-shrl/internal/util/validate"

	"github.com/labstack/echo/v4"
	echoMiddleware "github.com/labstack/echo/v4/middleware"
	"go.uber.org/zap"
)

// RunServer blocks until a shutdown signal or a fatal server error; the error is non-nil only for the latter.
func RunServer(appCtx *AppCtx) error {

	logger.Init(appCtx.Config.App)
	api.Debug = appCtx.Config.App.Debug && appCtx.Config.App.Environment != "production"

	e := echo.New()
	e.HideBanner = true
	e.HidePort = true
	appCtx.Echo = e

	// Single place that turns a returned error into a response. 5xx causes are logged by api.HandleError.
	e.HTTPErrorHandler = func(err error, c echo.Context) {
		if c.Response().Committed {
			return
		}
		var he *echo.HTTPError
		if errors.As(err, &he) {
			if he.Internal != nil {
				logger.WithCtx(c.Request().Context()).Error("http error", zap.Error(he.Internal), zap.Int("status", he.Code))
			}
			_ = api.FailStatus(c, he.Code, fmt.Sprint(he.Message), "http.error")
			return
		}
		_ = api.HandleError(c, err)
	}

	// RequestLogger is outermost so panics recovered below still produce a request log line with status 500.
	e.Use(midx.RequestLogger())
	e.Use(echoMiddleware.RecoverWithConfig(echoMiddleware.RecoverConfig{
		LogErrorFunc: func(c echo.Context, err error, stack []byte) error {
			logger.WithCtx(c.Request().Context()).Error("panic recovered", zap.Error(err), zap.ByteString("stack", stack))
			return err
		},
	}))
	e.Use(midx.RequestTimeout(time.Duration(appCtx.Config.App.ContextTimeout) * time.Second))
	origins := []string{"*"}
	if appCtx.Config.App.CORSOrigins != "" {
		origins = strings.Split(appCtx.Config.App.CORSOrigins, ",")
	}
	e.Use(echoMiddleware.CORSWithConfig(echoMiddleware.CORSConfig{
		AllowOrigins: origins,
		AllowMethods: []string{http.MethodGet, http.MethodHead, http.MethodPut, http.MethodPatch, http.MethodPost, http.MethodDelete},
	}))

	e.Validator = validate.NewValidator()

	route.RegistryRoute(e, route.Deps{
		Config:   appCtx.Config,
		Postgres: appCtx.Postgres,
		Redis:    appCtx.Redis,
	})

	// pprof: localhost only, never in production.
	var pprofSrv *http.Server
	if appCtx.Config.App.Environment != "production" {
		pprofSrv = &http.Server{Addr: "127.0.0.1:6060"}
		go func() {
			if err := pprofSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				logger.Log.Error("pprof server error", zap.Error(err))
			}
		}()
	}

	serverErr := make(chan error, 1)
	go func() {
		logger.Log.Info("http server started", zap.String("port", appCtx.Config.App.HTTPPort))
		if err := e.Start(":" + appCtx.Config.App.HTTPPort); err != nil && err != http.ErrServerClosed {
			serverErr <- err
		}
	}()

	// SIGTERM is what Docker/Kubernetes send on stop; SIGINT is Ctrl+C.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	var runErr error
	select {
	case sig := <-quit:
		logger.Log.Info("shutdown signal received", zap.String("signal", sig.String()))
	case runErr = <-serverErr:
		logger.Log.Error("http server failed", zap.Error(runErr))
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if pprofSrv != nil {
		_ = pprofSrv.Shutdown(ctx)
	}
	if err := e.Shutdown(ctx); err != nil {
		logger.Log.Error("http server shutdown", zap.Error(err))
	}

	logger.Sync()
	return runErr
}
