package notify

import (
	"context"
	"example.com/paleo-prep-campaign/internal/domain"
	"sync"
)

type Dispatcher struct {
	mu          sync.RWMutex
	subscribers []Subscriber
	history     []domain.Event
}

func NewDispatcher() *Dispatcher { return &Dispatcher{} }
func (d *Dispatcher) Subscribe(subscriber Subscriber) {
	d.mu.Lock()
	d.subscribers = append(d.subscribers, subscriber)
	d.mu.Unlock()
}
func (d *Dispatcher) Publish(ctx context.Context, event domain.Event) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	d.mu.Lock()
	d.history = append(d.history, event)
	subscribers := append([]Subscriber(nil), d.subscribers...)
	d.mu.Unlock()
	for _, subscriber := range subscribers {
		if err := ctx.Err(); err != nil {
			return err
		}
		subscriber.Handle(event)
	}
	return nil
}
func (d *Dispatcher) Count() int { d.mu.RLock(); defer d.mu.RUnlock(); return len(d.history) }
