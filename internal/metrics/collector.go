package metrics

import (
	"example.com/paleo-prep-campaign/internal/domain"
	"sync"
)

type Collector struct {
	mu     sync.RWMutex
	counts map[domain.EventKind]int
}

func New() *Collector                           { return &Collector{counts: make(map[domain.EventKind]int)} }
func (c *Collector) Observe(event domain.Event) { c.mu.Lock(); c.counts[event.Kind]++; c.mu.Unlock() }
