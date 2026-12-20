package domain

import (
	"log/slog"
	"sync"
)

type Events interface {
	SendEvent(name string)
}

type Waiter interface {
	StartWaiting()
}
type MakeSender interface {
	Make(Handler MakerDeleter) (Waiter, Events, error)
}

const GoroutinesNum = 6

type Goroutines struct {
	ch        chan string
	errorChan chan error
	wg        *sync.WaitGroup
	d         Delete
}

func NewEvents() *Goroutines {
	return &Goroutines{}
}

func (g *Goroutines) SendEvent(name string) {
	g.ch <- name
}

func (g *Goroutines) StartWaiting() {
	for range GoroutinesNum {
		g.wg.Add(1)
		go func(d Delete, errChan chan error) {
			defer g.wg.Done()
			for v := range g.ch {
				err := g.d.Deleter(v)
				if err != nil {
					errChan <- err
				}
			}
		}(g.d, g.errorChan)
	}
	g.wg.Add(1)
	go func() {
		for err := range g.errorChan {
			slog.Error("Error to delete a file", "ERROR", err)
		}
	}()

	g.wg.Wait()
}

func (g *Goroutines) Make(handler Delete) (Waiter, Events) {
	g.ch = make(chan string, 20)
	g.wg = &sync.WaitGroup{}
	g.d = handler
	return g, g
}
