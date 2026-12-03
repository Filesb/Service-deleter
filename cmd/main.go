package main

import (
	"DeleterServer/domain"
	"DeleterServer/drivers/_redis"
	"DeleterServer/drivers/_s3"
	"log/slog"
)

func main() {
	newS3Deleter := _s3.NewS3Deleter()
	handler, events, err := domain.NewEvents().Make(newS3Deleter)
	if err != nil {
		slog.Error("Error to make a waiter", "ERROR", err)
		return
	}
	catcher, err := _redis.NewRedisCatch().Make(events)
	if err != nil {
		slog.Error("Error to start redis catcher", "ERROR", err)
		return
	}

	go func() {
		catcher.Start()
	}()

	handler.StartWaiting()
}
