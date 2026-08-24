package app

import (
	"context"
	"example.com/paleo-prep-campaign/internal/domain"
)

type ReceiveInput struct {
	CatalogCode string `json:"catalog_code"`
	Locality    string `json:"locality"`
	Material    string `json:"material"`
}

func (s *Service) ReceiveSpecimen(ctx context.Context, input ReceiveInput) (domain.Specimen, error) {
	if err := ctx.Err(); err != nil {
		return domain.Specimen{}, err
	}
	item, err := domain.NewSpecimen(s.ids.Next("sp"), input.CatalogCode, input.Locality, input.Material, s.clock.Now())
	if err != nil {
		return domain.Specimen{}, err
	}
	if err := s.store.CreateSpecimen(item); err != nil {
		return domain.Specimen{}, err
	}
	if err := s.publish(ctx, string(domain.EventSpecimenReceived), item.ID, ""); err != nil {
		return domain.Specimen{}, err
	}
	return item, nil
}
