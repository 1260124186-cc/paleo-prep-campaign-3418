package app

import (
	"context"
	"example.com/paleo-prep-campaign/internal/domain"
	"fmt"
)

func (s *Service) PlanAdvisory(ctx context.Context, specimenID string) (domain.PlanAdvisory, error) {
	if err := ctx.Err(); err != nil {
		return domain.PlanAdvisory{}, err
	}
	specimen, plan, observations, err := s.store.AdvisoryInputs(specimenID)
	if err != nil {
		return domain.PlanAdvisory{}, err
	}
	if plan.ID == "" {
		return domain.BuildPlanAdvisory(specimen, *(*domain.Plan)(nil), observations), fmt.Errorf("%w: specimen %s has no plan", domain.ErrNotFound, specimen.ID)
	}
	return domain.BuildPlanAdvisory(specimen, plan, observations), nil
}
