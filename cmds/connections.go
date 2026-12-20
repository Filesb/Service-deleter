package main

import (
	"DeleterServer/drivers/_redis"
	"DeleterServer/drivers/_s3"

	"github.com/redis/go-redis/v9"
)

type Connections struct {
	S3    *_s3.ConnectCredentials
	Redis *redis.Client
}

func GetConnections() (Connections, error) {
	s3Conn, err := _s3.ConnectS3()
	if err != nil {
		return Connections{}, err
	}
	redisConn, err := _redis.ConnectRedis()
	if err != nil {
		return Connections{}, err
	}
	return Connections{S3: s3Conn, Redis: redisConn}, nil
}
