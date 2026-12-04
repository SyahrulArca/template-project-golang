package infras

import (
	"net/url"
	"testing"

	"go-template-shrl/config"
)

func TestNewOptionalPostgres_requiresMaxOpenConns(t *testing.T) {
	cfg := &config.Config{Postgres: config.Postgres{Host: "localhost", MaxOpenConns: 0}}
	db, _, err := NewOptionalPostgres(cfg)
	if err == nil || db != nil {
		t.Fatalf("want error without POSTGRES_MAX_OPEN_CONNS, got db=%v err=%v", db, err)
	}
}

func TestPostgresDSN_escapesPassword(t *testing.T) {
	dsn := config.Postgres{Host: "db", User: "app", Password: "p@ss:w/rd?#", DBName: "main"}.DSN()
	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatal(err)
	}
	if pw, _ := u.User.Password(); pw != "p@ss:w/rd?#" || u.Host != "db:5432" || u.Query().Get("sslmode") != "disable" {
		t.Fatalf("dsn %q parsed wrong: pw=%q host=%q", dsn, pw, u.Host)
	}
}
