package main

import (
	"DeleterServer/drivers/_redis"
	"DeleterServer/drivers/_s3"
	"DeleterServer/drivers/etcd"

	"github.com/redis/go-redis/v9"
	clientv3 "go.etcd.io/etcd/client/v3"
)

type Connections struct {
	S3    *_s3.ConnectCredentials
	Redis *redis.Client
	Etcd  *clientv3.Client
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
	etcdConn, err := etcd.GetConnectEtcd()
	if err != nil {
		return Connections{}, err
	}
	return Connections{S3: s3Conn, Redis: redisConn, Etcd: etcdConn}, nil
}
