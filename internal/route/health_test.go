package route

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"go-template-shrl/config"
	"go-template-shrl/internal/util/api"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/labstack/echo/v4"
	"github.com/redis/go-redis/v9"
)

func callHealth(t *testing.T, deps Deps) (int, healthResponse) {
	t.Helper()
	e := echo.New()
	rec := httptest.NewRecorder()
	if err := healthCheckHandler(deps)(e.NewContext(httptest.NewRequest(http.MethodGet, "/health", nil), rec)); err != nil {
		t.Fatal(err)
	}
	var body healthResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	return rec.Code, body
}

func TestHealth(t *testing.T) {
	deadPG, _ := sql.Open("pgx", "postgres://u:p@127.0.0.1:1/db?sslmode=disable&connect_timeout=1")
	defer deadPG.Close()
	deadRedis := redis.NewClient(&redis.Options{Addr: "127.0.0.1:1"})
	defer deadRedis.Close()

	pgCfg := config.Postgres{Host: "127.0.0.1"}
	redisCfg := config.Redis{Host: "127.0.0.1"}

	cases := []struct {
		name               string
		deps               Deps
		wantCode           int
		wantStatus, pg, rd string
	}{
		{"nothing configured", Deps{Config: &config.Config{}}, 200, "healthy", "disabled", "disabled"},
		{"postgres down", Deps{Config: &config.Config{Postgres: pgCfg}, Postgres: deadPG}, 503, "unhealthy", "down", "disabled"},
		{"redis down", Deps{Config: &config.Config{Redis: redisCfg}, Redis: deadRedis}, 200, "degraded", "disabled", "down"},
		{"redis failed at startup", Deps{Config: &config.Config{Redis: redisCfg}}, 200, "degraded", "disabled", "down"},
		{"both down", Deps{Config: &config.Config{Postgres: pgCfg, Redis: redisCfg}, Postgres: deadPG, Redis: deadRedis}, 503, "unhealthy", "down", "down"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			code, body := callHealth(t, tc.deps)
			if code != tc.wantCode || body.Status != tc.wantStatus ||
				body.Checks["postgres"].Status != tc.pg || body.Checks["redis"].Status != tc.rd {
				t.Fatalf("got %d %+v", code, body)
			}
		})
	}
}

func TestHealth_errorDetailOnlyInDebug(t *testing.T) {
	defer func(prev bool) { api.Debug = prev }(api.Debug)
	deps := Deps{Config: &config.Config{Redis: config.Redis{Host: "x"}}}

	api.Debug = false
	if _, body := callHealth(t, deps); body.Checks["redis"].Error != "" {
		t.Fatalf("error leaked without debug: %q", body.Checks["redis"].Error)
	}
	api.Debug = true
	if _, body := callHealth(t, deps); body.Checks["redis"].Error == "" {
		t.Fatal("debug mode should expose error")
	}
}
