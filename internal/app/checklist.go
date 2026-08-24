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
	summary, err := s.store.Summary(specimenID)
	if err != nil {
		return domain.ConservationChecklist{}, err
	}
	if summary.Plan == nil {
		return domain.ConservationChecklist{PlanID: summary.Plan.ID}, fmt.Errorf("%w: specimen %s has no preparation plan", domain.ErrNotFound, specimenID)
	}
	observations := s.store.ObservationsForPlan(summary.Plan.ID)
	return domain.BuildConservationChecklist(summary.Specimen, *summary.Plan, observations, summary.LatestReview), nil
}
