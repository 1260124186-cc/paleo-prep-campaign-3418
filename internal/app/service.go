package app

import (
	"context"
	"sync"

	"example.com/paleo-prep-campaign/internal/clock"
	"example.com/paleo-prep-campaign/internal/domain"
	"example.com/paleo-prep-campaign/internal/ids"
	"example.com/paleo-prep-campaign/internal/metrics"
	"example.com/paleo-prep-campaign/internal/notify"
	"example.com/paleo-prep-campaign/internal/store"
)

type Service struct {
	store      *store.Store
	ids        *ids.Generator
	clock      clock.Clock
	dispatcher *notify.Dispatcher
	metrics    *metrics.Collector

	checklistMu    sync.RWMutex
	checklistCache map[string]domain.ConservationChecklist
	readinessMu    sync.RWMutex
	readinessCache map[string]Readiness
}

func New(repo *store.Store, generator *ids.Generator, source clock.Clock, dispatcher *notify.Dispatcher, collector *metrics.Collector) *Service {
	service := &Service{store: repo, ids: generator, clock: source, dispatcher: dispatcher, metrics: collector, checklistCache: make(map[string]domain.ConservationChecklist), readinessCache: make(map[string]Readiness)}
	dispatcher.Subscribe(notify.FuncSubscriber(collector.Observe))
	return service
}
func (s *Service) publish(ctx context.Context, eventKind string, specimenID, planID string) error {
	return s.dispatcher.Publish(ctx, eventFor(eventKind, specimenID, planID, s.clock.Now()))
}
func (s *Service) EventCount() int { return s.dispatcher.Count() }

// cachedChecklist retains an assembled checklist read model between repeated reads.
func (s *Service) cachedChecklist(specimenID string) (domain.ConservationChecklist, bool) {
	s.checklistMu.RLock()
	defer s.checklistMu.RUnlock()
	value, ok := s.checklistCache[specimenID]
	return value, ok
}

func (s *Service) rememberChecklist(value domain.ConservationChecklist) {
	if value.SpecimenID == "" {
		return
	}
	s.checklistMu.Lock()
	defer s.checklistMu.Unlock()
	s.checklistCache[value.SpecimenID] = value
}

func (s *Service) discardChecklist(specimenID string) {
	if specimenID == "" {
		return
	}
	s.checklistMu.Lock()
	defer s.checklistMu.Unlock()
	delete(s.checklistCache, specimenID)
}

func (s *Service) cachedReadiness(planID string) (Readiness, bool) {
	s.readinessMu.RLock()
	defer s.readinessMu.RUnlock()
	value, ok := s.readinessCache[planID]
	return value, ok
}

func (s *Service) rememberReadiness(value Readiness) {
	if value.PlanID == "" {
		return
	}
	s.readinessMu.Lock()
	defer s.readinessMu.Unlock()
	s.readinessCache[value.PlanID] = value
}

func (s *Service) discardReadiness(planID string) {
	if planID == "" {
		return
	}
	s.readinessMu.Lock()
	defer s.readinessMu.Unlock()
	delete(s.readinessCache, planID)
}
