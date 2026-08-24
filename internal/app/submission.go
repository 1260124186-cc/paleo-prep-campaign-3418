package app

import (
	"context"
	"example.com/paleo-prep-campaign/internal/domain"
)

func (s *Service) SubmitPlan(ctx context.Context, planID string) (domain.Plan, error) {
	if err := ctx.Err(); err != nil {
		return domain.Plan{}, err
	}
	plan, err := s.store.GetPlan(planID)
	if err != nil {
		return domain.Plan{}, err
	}
	observations := s.store.ObservationsForPlan(planID)
	if err := domain.ValidateSubmissionReadiness(plan, observations); err != nil {
		return domain.Plan{}, err
	}
	specimen, err := s.store.GetSpecimen(plan.SpecimenID)
	if err != nil {
		return domain.Plan{}, err
	}
	now := s.clock.Now()
	if err := plan.Transition(domain.PlanSubmitted, now); err != nil {
		return domain.Plan{}, err
	}
	if err := specimen.Transition(domain.SpecimenAwaitingReview, now); err != nil {
		return domain.Plan{}, err
	}
	if err := s.store.UpdatePlan(plan); err != nil {
		return domain.Plan{}, err
	}
	if err := s.store.UpdateSpecimen(specimen); err != nil {
		return domain.Plan{}, err
	}
	s.discardChecklist(specimen.ID)
	s.discardReadiness(plan.ID)
	if err := s.publish(ctx, string(domain.EventPlanSubmitted), specimen.ID, plan.ID); err != nil {
		return domain.Plan{}, err
	}
	return plan, nil
}
