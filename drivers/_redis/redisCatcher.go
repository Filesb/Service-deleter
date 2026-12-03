package _redis

import (
	"DeleterServer/domain"
	"context"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
)

type Catch struct {
	eventHandler domain.Events
	ctx          context.Context
	cancel       context.CancelFunc
	rdb          *redis.Client
}

func NewRedisCatch() *Catch {
	return &Catch{}
}

func (c *Catch) Start() {
	defer c.rdb.Close()
	defer c.cancel()
	pubsub := c.rdb.Subscribe(c.ctx, "__keyevent@0__:expired")
	if _, err := pubsub.Receive(c.ctx); err != nil {
		log.Fatal("Error to get confirmation", "Error", err)
	}
	defer pubsub.Close()

	for msg := range pubsub.Channel() {
		c.eventHandler.SendEvent(msg.Payload)
	}

}

func (c *Catch) Make(events domain.Events) (domain.Catcher, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 7*time.Second)
	c.ctx = ctx
	c.cancel = cancel
	c.rdb = connectRedis()

	c.eventHandler = events

	return c, nil
}

func connectRedis() *redis.Client {

	rdb := redis.NewClient(&redis.Options{
		Network: "",
		Addr:    "",
	})
	return rdb
}
