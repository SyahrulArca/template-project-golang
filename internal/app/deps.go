package app

import (
	"database/sql"

	"go-template-shrl/config"
	"go-template-shrl/infras"

	"github.com/labstack/echo/v4"
	"github.com/redis/go-redis/v9"
)

type AppCtx struct {
	Postgres *sql.DB
	Redis    *redis.Client
	Echo     *echo.Echo
	Config   *config.Config
}

// InitializeAppContext builds every shared dependency. New infra/integration clients are added
// here; cleanup closes them in reverse order of creation.
func InitializeAppContext() (*AppCtx, func(), error) {
	cfg := config.NewConfig()

	pg, closePG, err := infras.NewOptionalPostgres(cfg)
	if err != nil {
		return nil, nil, err
	}
	rdb, closeRedis := infras.NewOptionalRedis(cfg)

	cleanup := func() {
		closeRedis()
		closePG()
	}
	return &AppCtx{Config: cfg, Postgres: pg, Redis: rdb}, cleanup, nil
}
