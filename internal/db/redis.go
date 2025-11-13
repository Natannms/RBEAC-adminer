package db

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"

	"github.com/valeai/multitenant-auth-service/internal/config"
)

func ConnectRedis(cfg *config.Config) *redis.Client {
	addr := fmt.Sprintf("%s:%s", cfg.RedisHost, cfg.RedisPort)
	return redis.NewClient(&redis.Options{
		Addr: addr,
	})
}

func PingRedis(ctx context.Context, client *redis.Client) error {
	_, err := client.Ping(ctx).Result()
	return err
}