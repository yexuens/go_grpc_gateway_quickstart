package redisclient

import (
	"github.com/redis/go-redis/v9"
	"go.uber.org/fx"
)

func NewRedisClient() *redis.Client {
	return redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "", // no password set
		DB:       0,  // use default DB
	})
}

var RedisClientModule = fx.Module(
	"redis",
	fx.Provide(NewRedisClient),
)
