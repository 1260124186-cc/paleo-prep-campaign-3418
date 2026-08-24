package store

import (
	"example.com/paleo-prep-campaign/internal/domain"
	"fmt"
)

func (s *Store) AppendReview(item domain.Review) error {
	s.mu.Lock()
	plan, exists := s.plans[item.PlanID]
	if !exists || plan.ID == "" {
		return fmt.Errorf("%w: plan %s", domain.ErrNotFound, item.PlanID)
	}
	s.reviews[item.PlanID] = append(s.reviews[item.PlanID], item)
	s.mu.Unlock()
	return nil
}

func (s *Store) LatestReview(planID string) *domain.Review {
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := s.reviews[planID]
	if len(items) == 0 {
		return nil
	}
	result := items[len(items)-1]
	return &result
}
