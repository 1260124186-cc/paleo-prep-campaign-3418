package app

import (
	"context"
	"example.com/paleo-prep-campaign/internal/domain"
)

func (s *Service) GetSummary(ctx context.Context, specimenID string) (domain.Summary, error) {
	if err := ctx.Err(); err != nil {
		return domain.Summary{}, err
	}
	return s.store.Summary(specimenID)
}
func (s *Service) GetDashboard(ctx context.Context) (domain.Dashboard, error) {
	if err := ctx.Err(); err != nil {
		return domain.Dashboard{}, err
	}
	return s.store.Dashboard(s.EventCount()), nil
}
