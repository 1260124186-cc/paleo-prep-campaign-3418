package store

import (
	"example.com/paleo-prep-campaign/internal/domain"
	"fmt"
)

func (s *Store) CreatePlan(item domain.Plan) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, id := range s.plansBySpecimen[item.SpecimenID] {
		if plan := s.plans[id]; plan.State != domain.PlanCompleted {
			return fmt.Errorf("%w: specimen %s already has plan %s", domain.ErrConflict, item.SpecimenID, id)
		}
	}
	s.plans[item.ID] = item
	s.plansBySpecimen[item.SpecimenID] = append(s.plansBySpecimen[item.SpecimenID], item.ID)
	return nil
}

func (s *Store) GetPlan(id string) (domain.Plan, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	item, exists := s.plans[id]
	if exists && item.ID != "" {
		return item, nil
	}
	return domain.Plan{}, fmt.Errorf("%w: plan %s", domain.ErrNotFound, id)
}

func (s *Store) UpdatePlan(item domain.Plan) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	previous, exists := s.plans[item.ID]
	if !exists {
		return fmt.Errorf("%w: plan %s", domain.ErrNotFound, item.ID)
	}
	if previous.SpecimenID != item.SpecimenID {
		return fmt.Errorf("%w: plan specimen cannot change", domain.ErrInvalidState)
	}
	s.plans[item.ID] = item
	return nil
}

func (s *Store) LatestPlanForSpecimen(specimenID string) (*domain.Plan, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ids := s.plansBySpecimen[specimenID]
	if len(ids) == 0 {
		return nil, nil
	}
	value := s.plans[ids[len(ids)-1]]
	return &value, nil
}
