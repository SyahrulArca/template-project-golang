package midx

import (
	"net/http"

	"go-template-shrl/config"
	"go-template-shrl/internal/util/api"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"golang.org/x/time/rate"
)

func RateLimiter(cfg config.App) echo.MiddlewareFunc {
	rps := cfg.RateLimitRate
	if rps == 0 {
		rps = 5
	}
	burst := cfg.RateLimitBurst
	if burst == 0 {
		burst = 10
	}

	return middleware.RateLimiterWithConfig(middleware.RateLimiterConfig{
		Store: middleware.NewRateLimiterMemoryStoreWithConfig(
			middleware.RateLimiterMemoryStoreConfig{
				Rate:  rate.Limit(rps),
				Burst: burst,
			},
		),
		IdentifierExtractor: func(c echo.Context) (string, error) {
			return c.RealIP(), nil
		},
		DenyHandler: func(c echo.Context, identifier string, err error) error {
			return api.FailStatus(c, http.StatusTooManyRequests, "too many requests, please try again later", "http.rate_limited")
		},
	})
}
