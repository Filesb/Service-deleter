package etcd

import (
	"DeleterServer/domain"
	"context"
	"log/slog"

	clientv3 "go.etcd.io/etcd/client/v3"
)

type EtcdWatcher struct {
	conn          *clientv3.Client
	eventsManager domain.Events
	ch            clientv3.WatchChan
}

func NewEtcdWatcher(conn *clientv3.Client) *EtcdWatcher {
	return &EtcdWatcher{conn: conn}
}

func (e *EtcdWatcher) Make(ctx context.Context, events domain.Events) (domain.Catcher, error) {
	ch := e.conn.Watch(ctx, "", clientv3.WithPrefix(), clientv3.WithFilterPut())
	e.ch = ch

	return e, nil
}

func (e *EtcdWatcher) Start() {
	for response := range e.ch {
		if err := response.Err(); err != nil {
			slog.Error("Etcd Watch error", "ERROR", err)
			return
		}

		for _, event := range response.Events {
			key := event.Kv.Key
			e.eventsManager.SendEvent(string(key))
		}
	}
}

func (e *EtcdWatcher) CloserSource() {
	e.conn.Close()
}
