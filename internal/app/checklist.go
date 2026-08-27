package app

import (
	"context"
	"fmt"

	"example.com/paleo-prep-campaign/internal/domain"
)

func (s *Service) ConservationChecklist(ctx context.Context, specimenID string) (domain.ConservationChecklist, error) {
	if err := ctx.Err(); err != nil {
		return domain.ConservationChecklist{}, err
	}
	if cached, ok := s.cachedChecklist(specimenID); ok {
		return cached, nil
	}
	summary, err := s.store.Summary(specimenID)
	if err != nil {
		return domain.ConservationChecklist{}, err
	}
	if summary.Plan == nil {
		return domain.ConservationChecklist{}, fmt.Errorf("%w: specimen %s has no preparation plan", domain.ErrNotFound, specimenID)
	}
	observations := s.store.ObservationsForPlan(summary.Plan.ID)
	checklist := domain.BuildConservationChecklist(summary.Specimen, *summary.Plan, observations, summary.LatestReview)
	s.rememberChecklist(checklist)
	return checklist, nil
}
