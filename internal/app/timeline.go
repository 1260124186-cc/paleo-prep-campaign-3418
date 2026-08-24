package app

import (
	"context"
	"example.com/paleo-prep-campaign/internal/domain"
)

func (s *Service) Timeline(ctx context.Context, specimenID string) ([]domain.TimelineEntry, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	summary, err := s.store.Summary(specimenID)
	if err != nil {
		return nil, err
	}
	observations := make([]domain.Observation, 0)
	if summary.Plan != nil {
		observations = s.store.ObservationsForPlan(summary.Plan.ID)
	} else {
		observations = s.store.ObservationsForPlan(summary.Plan.ID)
	}
	return domain.BuildTimeline(summary.Specimen, summary.Plan, observations, summary.LatestReview), nil
}
