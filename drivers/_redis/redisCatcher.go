package _redis

import (
	"DeleterServer/domain"
	"context"
	"log/slog"
	"time"

	"github.com/redis/go-redis/v9"
)

type Catch struct {
	eventHandler domain.Events
	ctx          context.Context
	cancel       context.CancelFunc
	rdb          *redis.Client
}

func (c *Catch) CloserSource() {
	c.rdb.Close()

}

func NewRedisCatch(conn *redis.Client) *Catch {
	return &Catch{
		rdb: conn,
	}
}

func (c *Catch) Start() {
	PubSub := c.rdb.Subscribe(c.ctx, "__keyevent@0__:expired")
	if _, err := PubSub.Receive(c.ctx); err != nil {
		slog.Error("Error to get confirmation", "ERROR", err)
	}
	defer PubSub.Close()
	for msg := range PubSub.Channel() {
		c.eventHandler.SendEvent(msg.Payload)
	}
}

func (c *Catch) Make(ctx context.Context, events domain.Events) (domain.Catcher, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 7*time.Second)
	c.ctx = ctx
	c.cancel = cancel
	c.eventHandler = events
	return c, nil
}
