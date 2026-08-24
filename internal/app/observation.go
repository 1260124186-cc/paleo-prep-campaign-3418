package app

import (
	"context"
	"example.com/paleo-prep-campaign/internal/domain"
	"fmt"
)

type ObservationInput struct {
	Stage    domain.ObservationStage `json:"stage"`
	Note     string                  `json:"note"`
	Observer string                  `json:"observer"`
}

func (s *Service) AddObservation(ctx context.Context, planID string, input ObservationInput) (domain.Observation, error) {
	if err := ctx.Err(); err != nil {
		return domain.Observation{}, err
	}
	plan, err := s.store.GetPlan(planID)
	if err != nil {
		return domain.Observation{}, err
	}
	if !plan.AcceptsObservations() {
		return domain.Observation{}, fmt.Errorf("%w: plan %s no longer accepts observations", domain.ErrInvalidState, plan.ID)
	}
	specimen, err := s.store.GetSpecimen(plan.SpecimenID)
	if err != nil {
		return domain.Observation{}, err
	}
	existing := s.store.ObservationsForPlan(planID)
	item, err := domain.NewObservation(s.ids.Next("ob"), planID, input.Stage, input.Note, input.Observer, s.clock.Now())
	if err != nil {
		return domain.Observation{}, err
	}
	if err := domain.ValidateObservationForPlan(plan, existing, item); err != nil {
		return domain.Observation{}, err
	}
	if err := domain.ValidateNoteForMaterial(specimen.Material, item); err != nil {
		return domain.Observation{}, err
	}
	if err := s.store.AppendObservation(item); err != nil {
		return domain.Observation{}, err
	}
	s.discardChecklist(specimen.ID)
	s.discardReadiness(plan.ID)
	if err := s.publish(ctx, string(domain.EventObservationAdded), plan.SpecimenID, plan.ID); err != nil {
		return domain.Observation{}, err
	}
	return item, nil
}
