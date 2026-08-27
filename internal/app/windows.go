package app

import (
	"context"
	"fmt"
	"time"

	"example.com/paleo-prep-campaign/internal/domain"
)

type PhaseWindowView struct {
	Windows   domain.PhaseWindowSet              `json:"windows"`
	Durations map[domain.ObservationStage]string `json:"durations"`
	Stages    []domain.ObservationStage          `json:"stages"`
	Active    *domain.PhaseWindow                `json:"active,omitempty"`
	Status    string                             `json:"status"`
	Complete  bool                               `json:"complete"`
	Pending   bool                               `json:"pending"`
}

func (s *Service) PhaseWindows(ctx context.Context, specimenID string) (PhaseWindowView, error) {
	if err := ctx.Err(); err != nil {
		return PhaseWindowView{}, err
	}
	summary, err := s.store.Summary(specimenID)
	if err != nil {
		return PhaseWindowView{}, err
	}
	if summary.Plan == nil {
		return PhaseWindowView{}, fmt.Errorf("%w: specimen %s has no preparation plan", domain.ErrNotFound, specimenID)
	}
	set := domain.BuildPhaseWindows(*summary.Plan, s.store.ObservationsForPlan(summary.Plan.ID))
	durations := domain.WindowDurations(set.Windows, s.clock.Now())
	formatted := make(map[domain.ObservationStage]string, len(durations))
	for stage, duration := range durations {
		formatted[stage] = displayDuration(duration)
	}
	active := domain.ActiveWindow(set.Windows)
	status := domain.WindowStatus(set)
	if active == nil {
		status = domain.DescribePhaseWindowLifecycle(set, active).ActiveLabel
	}
	return PhaseWindowView{Windows: set, Durations: formatted, Stages: domain.SortedWindowStages(set.Windows), Active: active, Status: status, Complete: domain.IsPhaseComplete(set), Pending: domain.HasPendingPhase(set)}, nil
}

func displayDuration(value time.Duration) string {
	if value <= 0 {
		return "0s"
	}
	if value < time.Minute {
		return value.Truncate(time.Second).String()
	}
	return value.Round(time.Second).String()
}
