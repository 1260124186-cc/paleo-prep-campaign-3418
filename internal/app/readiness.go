package app

import (
	"context"
	"example.com/paleo-prep-campaign/internal/domain"
)

type Readiness struct {
	PlanID   string                    `json:"plan_id"`
	Ready    bool                      `json:"ready"`
	Missing  []string                  `json:"missing"`
	Observed []domain.ObservationStage `json:"observed"`
	Progress domain.Progress           `json:"progress"`
}

func (s *Service) PlanReadiness(ctx context.Context, planID string) (Readiness, error) {
	if err := ctx.Err(); err != nil {
		return Readiness{}, err
	}
	plan, err := s.store.GetPlan(planID)
	if err != nil {
		return Readiness{}, err
	}
	observations := s.store.ObservationsForPlan(planID)
	result := domain.RubricForPlan(plan).Assess(observations)
	return Readiness{PlanID: plan.ID, Ready: result.Ready, Missing: result.Missing, Observed: result.Observed, Progress: domain.CalculateProgress(plan, observations)}, nil
}
