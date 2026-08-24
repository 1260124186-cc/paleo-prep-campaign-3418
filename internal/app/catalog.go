package app

import (
	"context"
	"example.com/paleo-prep-campaign/internal/domain"
)

func (s *Service) ListSpecimens(ctx context.Context, state domain.SpecimenState) ([]domain.Specimen, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return s.store.ListSpecimensByState(state), nil
}
