package infras

import (
	"context"
	"log"

	"go-template-shrl/config"

	"github.com/redis/go-redis/v9"
)

func NewOptionalRedis(cfg *config.Config) (*redis.Client, func()) {
	noop := func() {}
	if cfg == nil || cfg.Redis.Host == "" {
		log.Println("redis: not configured, skipping")
		return nil, noop
	}
	port := cfg.Redis.Port
	if port == "" {
		port = "6379"
	}
	client := redis.NewClient(&redis.Options{
		DB:       cfg.Redis.DB,
		Password: cfg.Redis.Password,
		Addr:     cfg.Redis.Host + ":" + port,
	})
	if err := client.Ping(context.Background()).Err(); err != nil {
		log.Printf("redis: unavailable, skipping: %v", err)
		_ = client.Close()
		return nil, noop
	}
	return client, func() { _ = client.Close() }
}
