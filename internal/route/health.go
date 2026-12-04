package route

import (
	"context"
	"net/http"
	"time"

	"go-template-shrl/config"
	"go-template-shrl/internal/util/api"

	"github.com/labstack/echo/v4"
)

const healthPingTimeout = time.Second

type healthCheck struct {
	Status  string `json:"status"` // up · down · disabled
	Latency string `json:"latency,omitempty"`
	Error   string `json:"error,omitempty"` // debug mode only: may contain internal hosts
}

type healthResponse struct {
	Status  string                 `json:"status"` // healthy · degraded · unhealthy
	Service string                 `json:"service"`
	Checks  map[string]healthCheck `json:"checks"`
}

// dependency is one infra/integration checked by /health. Every new infra or integration
// must be registered in healthDependencies (see .cursor/rules/health-check.mdc).
type dependency struct {
	name       string
	required   bool                        // down → unhealthy (503); otherwise down → degraded (200)
	configured bool                        // false → "disabled"
	ping       func(context.Context) error // nil → client never created → "down"
}

func healthDependencies(deps Deps) []dependency {
	cfg := deps.Config
	if cfg == nil {
		cfg = &config.Config{}
	}
	var pgPing, redisPing func(context.Context) error
	if deps.Postgres != nil {
		pgPing = deps.Postgres.PingContext
	}
	if deps.Redis != nil {
		redisPing = func(ctx context.Context) error { return deps.Redis.Ping(ctx).Err() }
	}
	return []dependency{
		{name: "postgres", required: true, configured: cfg.Postgres.Host != "", ping: pgPing},
		{name: "redis", required: false, configured: cfg.Redis.Host != "", ping: redisPing},
	}
}

func runCheck(ctx context.Context, d dependency) healthCheck {
	if !d.configured {
		return healthCheck{Status: "disabled"}
	}
	if d.ping == nil {
		return healthCheck{Status: "down", Error: debugOnly("not connected since startup")}
	}
	ctx, cancel := context.WithTimeout(ctx, healthPingTimeout)
	defer cancel()
	start := time.Now()
	if err := d.ping(ctx); err != nil {
		return healthCheck{Status: "down", Latency: time.Since(start).String(), Error: debugOnly(err.Error())}
	}
	return healthCheck{Status: "up", Latency: time.Since(start).String()}
}

func debugOnly(msg string) string {
	if api.Debug {
		return msg
	}
	return ""
}

func healthCheckHandler(deps Deps) echo.HandlerFunc {
	name := "go-template-shrl"
	if deps.Config != nil && deps.Config.App.Name != "" {
		name = deps.Config.App.Name
	}
	dependencies := healthDependencies(deps)

	return func(c echo.Context) error {
		res := healthResponse{Status: "healthy", Service: name, Checks: map[string]healthCheck{}}
		code := http.StatusOK
		for _, d := range dependencies {
			chk := runCheck(c.Request().Context(), d)
			res.Checks[d.name] = chk
			if chk.Status != "down" {
				continue
			}
			if d.required {
				res.Status, code = "unhealthy", http.StatusServiceUnavailable
			} else if res.Status == "healthy" {
				res.Status = "degraded"
			}
		}
		return c.JSON(code, res)
	}
}
