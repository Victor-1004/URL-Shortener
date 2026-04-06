package cache

import (
	"url-shortener/internal/config"

	"github.com/redis/go-redis/v9"
)

func NewRedisClient(config *config.RedisConfig) *redis.Client {
	return redis.NewClient(
		&redis.Options{
			Addr:     config.Host + ":" + config.Port,
			Password: config.Password,
			DB:       config.DB,
		},
	)
}
