package app

import (
	"context"
	"example.com/paleo-prep-campaign/internal/domain"
)

type PlanInput struct {
	Technique string           `json:"technique"`
	RiskLevel domain.RiskLevel `json:"risk_level"`
}

func (s *Service) CreatePlan(ctx context.Context, specimenID string, input PlanInput) (domain.Plan, error) {
	if err := ctx.Err(); err != nil {
		return domain.Plan{}, err
	}
	specimen, err := s.store.GetSpecimen(specimenID)
	if err != nil {
		return domain.Plan{}, err
	}
	if err := domain.ValidateTechniqueForMaterial(specimen.Material, input.Technique); err != nil {
		return domain.Plan{}, err
	}
	existing, err := s.store.LatestPlanForSpecimen(specimenID)
	if err != nil {
		return domain.Plan{}, err
	}
	if err := domain.CanCreatePlan(specimen, existing != nil && existing.State != domain.PlanCompleted); err != nil {
		return domain.Plan{}, err
	}
	plan, err := domain.NewPlan(s.ids.Next("pl"), specimenID, input.Technique, input.RiskLevel, s.clock.Now())
	if err != nil {
		return domain.Plan{}, err
	}
	if err := specimen.Transition(domain.SpecimenPreparing, s.clock.Now()); err != nil {
		return domain.Plan{}, err
	}
	if err := s.store.CreatePlan(plan); err != nil {
		return domain.Plan{}, err
	}
	if err := s.store.UpdateSpecimen(specimen); err != nil {
		return domain.Plan{}, err
	}
	s.discardChecklist(specimenID)
	s.discardReadiness(plan.ID)
	if err := s.publish(ctx, string(domain.EventPlanStarted), specimenID, plan.ID); err != nil {
		return domain.Plan{}, err
	}
	return plan, nil
}
