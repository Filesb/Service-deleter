package main

import (
	"errors"
	"log/slog"
	"os"

	"DeleterServer/domain"
	"DeleterServer/drivers/_redis"
	"DeleterServer/drivers/_s3"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(".env"); err != nil && !errors.Is(err, os.ErrNotExist) {
		slog.Error("Failed to load .env")
		os.Exit(1)
	}

	connections, err := GetConnections()
	if err != nil {
		return
	}
	newS3Deleter, err := _s3.NewS3Deleter(connections.S3).Make()
	if err != nil {
		slog.Error("Error to make a waiter", "ERROR", err)
		return
	}

	handler, events := domain.NewEvents().Make(newS3Deleter)
	catcher, err := _redis.NewRedisCatch(connections.Redis).Make(events)
	if err != nil {
		slog.Error("Error to start redis catcher", "ERROR", err)
		return
	}
	defer func() {
		if err := recover(); err != nil {
			slog.Error("Error from recovery", "Error", err)
			newS3Deleter.CloseSource()
			catcher.CloserSource()
		}

	}()
	go func() {
		catcher.Start()
	}()
	handler.StartWaiting()
}
