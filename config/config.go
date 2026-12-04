package config

import (
	"net"
	"net/url"
	"time"

	"github.com/spf13/viper"
)

type App struct {
	Name           string  `json:"name"`
	Environment    string  `json:"environment"`
	Debug          bool    `json:"debug"`
	HTTPPort       string  `json:"http_port"`
	LogLevel       string  `json:"log_level"`
	LogTimeFormat  string  `json:"time_format"`
	LogMaxSize     int     `json:"log_max_size"`
	LogMaxBackups  int     `json:"log_max_backups"`
	LogMaxAge      int     `json:"log_max_age"`
	ContextTimeout int     `json:"context_timeout"`
	CORSOrigins    string  `json:"cors_origins"`
	RateLimitRate  float64 `json:"rate_limit_rate"`
	RateLimitBurst int     `json:"rate_limit_burst"`
}

type Redis struct {
	DB       int    `json:"redis_db"`
	Host     string `json:"redis_host"`
	Port     string `json:"redis_port"`
	Password string `json:"redis_password"`
}

type Postgres struct {
	Host            string        `json:"postgres_host"`
	Port            string        `json:"postgres_port"`
	User            string        `json:"postgres_user"`
	Password        string        `json:"postgres_password"`
	DBName          string        `json:"postgres_db"`
	SSLMode         string        `json:"postgres_sslmode"`
	MaxOpenConns    int           `json:"postgres_max_open_conns"`
	MaxIdleConns    int           `json:"postgres_max_idle_conns"`
	ConnMaxLifetime time.Duration `json:"postgres_conn_max_lifetime"`
	ConnMaxIdleTime time.Duration `json:"postgres_conn_max_idle_time"`
}

// DSN builds a postgres:// URL; user/password are escaped so special characters are safe.
func (p Postgres) DSN() string {
	port := p.Port
	if port == "" {
		port = "5432"
	}
	sslMode := p.SSLMode
	if sslMode == "" {
		sslMode = "disable"
	}
	u := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(p.User, p.Password),
		Host:     net.JoinHostPort(p.Host, port),
		Path:     "/" + p.DBName,
		RawQuery: url.Values{"sslmode": {sslMode}}.Encode(),
	}
	return u.String()
}

type Config struct {
	App      App
	Redis    Redis
	Postgres Postgres
}

func withDefault(v, def string) string {
	if v == "" {
		return def
	}
	return v
}

func NewConfig() *Config {
	return &Config{
		App: App{
			Name:           viper.GetString("APP_NAME"),
			Environment:    viper.GetString("APP_ENV"),
			Debug:          viper.GetBool("APP_DEBUG"),
			HTTPPort:       withDefault(viper.GetString("APP_PORT"), "8080"),
			ContextTimeout: viper.GetInt("APP_CONTEXT_TIMEOUT"),
			LogLevel:       viper.GetString("LOG_LEVEL"),
			LogTimeFormat:  viper.GetString("LOG_TIME_FORMAT"),
			LogMaxSize:     viper.GetInt("LOG_MAX_SIZE"),
			LogMaxBackups:  viper.GetInt("LOG_MAX_BACKUPS"),
			LogMaxAge:      viper.GetInt("LOG_MAX_AGE"),
			CORSOrigins:    viper.GetString("CORS_ORIGINS"),
			RateLimitRate:  viper.GetFloat64("RATE_LIMIT_RATE"),
			RateLimitBurst: viper.GetInt("RATE_LIMIT_BURST"),
		},
		Redis: Redis{
			DB:       viper.GetInt("REDIS_DB"),
			Host:     viper.GetString("REDIS_HOST"),
			Port:     viper.GetString("REDIS_PORT"),
			Password: viper.GetString("REDIS_PASS"),
		},
		Postgres: Postgres{
			Host:            viper.GetString("POSTGRES_HOST"),
			Port:            viper.GetString("POSTGRES_PORT"),
			User:            viper.GetString("POSTGRES_USER"),
			Password:        viper.GetString("POSTGRES_PASS"),
			DBName:          viper.GetString("POSTGRES_DB"),
			SSLMode:         viper.GetString("POSTGRES_SSLMODE"),
			MaxOpenConns:    viper.GetInt("POSTGRES_MAX_OPEN_CONNS"),
			MaxIdleConns:    viper.GetInt("POSTGRES_MAX_IDLE_CONNS"),
			ConnMaxLifetime: viper.GetDuration("POSTGRES_CONN_MAX_LIFETIME"),
			ConnMaxIdleTime: viper.GetDuration("POSTGRES_CONN_MAX_IDLE_TIME"),
		},
	}
}
