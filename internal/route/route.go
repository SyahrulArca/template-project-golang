package route

import (
	"database/sql"

	"go-template-shrl/config"

	"github.com/labstack/echo/v4"
	"github.com/redis/go-redis/v9"
)

type Deps struct {
	Config   *config.Config
	Postgres *sql.DB       // nil kalau Postgres tidak dikonfigurasi
	Redis    *redis.Client // nil kalau Redis tidak dikonfigurasi
}

func RegistryRoute(e *echo.Echo, deps Deps) {
	e.GET("/health", healthCheckHandler(deps))

	// Modul baru: api := e.Group("/api/v1", midx.RateLimiter(deps.Config.App))
	// lalu register<Domain>Routes(api) — lihat docs/architecture/readme.md.
}
