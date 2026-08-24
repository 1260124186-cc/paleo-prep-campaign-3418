package app

import (
	"context"
	"example.com/paleo-prep-campaign/internal/domain"
)

type Activity struct {
	PlanID           string           `json:"plan_id"`
	SpecimenID       string           `json:"specimen_id"`
	ObservationCount int              `json:"observation_count"`
	ReviewCount      int              `json:"review_count"`
	State            domain.PlanState `json:"state"`
}

func (s *Service) Activities(ctx context.Context) ([]Activity, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	items := s.store.ActivitySnapshot()
	result := make([]Activity, 0, len(items))
	for _, item := range items {
		result = append(result, Activity{PlanID: item.PlanID, SpecimenID: item.SpecimenID, ObservationCount: item.ObservationCount, ReviewCount: item.ReviewCount, State: item.State})
	}
	return result, nil
}
