package main

import (
	"DeleterServer/drivers/etcd"
	"context"
	"errors"
	"log/slog"
	"os"

	"golang.org/x/sync/errgroup"

	"DeleterServer/domain"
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
	g, ctx := errgroup.WithContext(context.Background())
	Ctxcancel, cancel := context.WithCancel(ctx)
	defer cancel()
	handler, events := domain.NewEvents().Make(newS3Deleter)

	etcdCatcher, err := etcd.NewEtcdWatcher(connections.Etcd).Make(Ctxcancel, events)
	defer func() {
		if err := recover(); err != nil {
			slog.Error("Error from recovery", "Error", err)
			newS3Deleter.CloseSource()
		}

	}()
	g.Go(func() error {
		etcdCatcher.Start()
		return nil
	})
	g.Go(func() error {
		handler.StartWaiting()
		return nil
	})
	slog.Info("Successfully started")
	g.Wait()
}
