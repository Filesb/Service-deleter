package _redis

import (
	"errors"
	"log/slog"
	"os"
	"time"

	"github.com/redis/go-redis/v9"
)

func ConnectRedis() (*redis.Client, error) {
	url := os.Getenv("redis_url")
	if url == "" {
		slog.Error("redis connection is empty")
		return nil, errors.New("redis connection is empty")
	}
	settings, err := redis.ParseURL(url)
	if err != nil {
		slog.Error("Error to parse a redis URL", "ERROR", err)
		return nil, err
	}
	settings = &redis.Options{
		DialerRetryTimeout: 110 * time.Millisecond,
		ReadBufferSize:     15360,
		WriteBufferSize:    7168,
	}

	return redis.NewClient(settings), nil
}
