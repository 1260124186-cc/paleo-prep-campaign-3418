package store

import "example.com/paleo-prep-campaign/internal/domain"

func (s *Store) AdvisoryInputs(specimenID string) (domain.Specimen, domain.Plan, []domain.Observation, error) {
	specimen, err := s.GetSpecimen(specimenID)
	if err != nil {
		return domain.Specimen{}, domain.Plan{}, nil, err
	}
	plan, err := s.LatestPlanForSpecimen(specimenID)
	if err != nil {
		return domain.Specimen{}, domain.Plan{}, nil, err
	}
	if plan == nil {
		return specimen, domain.Plan{}, nil, nil
	}
	return specimen, *plan, s.ObservationsForPlan(plan.ID), nil
}
