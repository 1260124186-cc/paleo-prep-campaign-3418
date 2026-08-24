package app

import (
	"context"
	"example.com/paleo-prep-campaign/internal/clock"
	"example.com/paleo-prep-campaign/internal/ids"
	"example.com/paleo-prep-campaign/internal/metrics"
	"example.com/paleo-prep-campaign/internal/notify"
	"example.com/paleo-prep-campaign/internal/store"
	"sync"
)

type Service struct {
	store              *store.Store
	ids                *ids.Generator
	clock              clock.Clock
	dispatcher         *notify.Dispatcher
	metrics            *metrics.Collector
	workflowMu         sync.RWMutex
	workflowSpecimenID string
}

func New(repo *store.Store, generator *ids.Generator, source clock.Clock, dispatcher *notify.Dispatcher, collector *metrics.Collector) *Service {
	service := &Service{store: repo, ids: generator, clock: source, dispatcher: dispatcher, metrics: collector}
	dispatcher.Subscribe(notify.FuncSubscriber(collector.Observe))
	return service
}
func (s *Service) publish(ctx context.Context, eventKind string, specimenID, planID string) error {
	return s.dispatcher.Publish(ctx, eventFor(eventKind, specimenID, planID, s.clock.Now()))
}
func (s *Service) EventCount() int { return s.dispatcher.Count() }

func (s *Service) rememberWorkflowSpecimen(specimenID string) {
	s.workflowMu.Lock()
	s.workflowSpecimenID = specimenID
	s.workflowMu.Unlock()
}

func (s *Service) currentWorkflowSpecimen() string {
	s.workflowMu.RLock()
	defer s.workflowMu.RUnlock()
	return s.workflowSpecimenID
}
