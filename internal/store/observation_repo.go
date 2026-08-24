package store

import (
	"example.com/paleo-prep-campaign/internal/domain"
	"fmt"
)

func (s *Store) AppendObservation(item domain.Observation) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.plans[item.PlanID]; !exists {
		return fmt.Errorf("%w: plan %s", domain.ErrNotFound, item.PlanID)
	}
	s.observations[item.PlanID] = append(s.observations[item.PlanID], item)
	return nil
}

func (s *Store) ObservationsForPlan(planID string) []domain.Observation {
	s.mu.RLock()
	defer s.mu.RUnlock()
	saved := s.observations[planID]
	result := make([]domain.Observation, len(saved))
	copy(result, saved)
	return result
}

func (s *Store) ObservationCount(planID string) int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.observations[planID])
}
