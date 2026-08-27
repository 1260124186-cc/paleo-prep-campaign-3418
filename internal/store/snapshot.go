package store

import (
	"example.com/paleo-prep-campaign/internal/domain"
	"sort"
)

func (s *Store) Summary(specimenID string) (domain.Summary, error) {
	specimen, err := s.GetSpecimen(specimenID)
	if err != nil {
		return domain.Summary{}, err
	}
	summary := domain.Summary{Specimen: specimen}
	plan, err := s.LatestPlanForSpecimen(specimenID)
	if err != nil {
		return domain.Summary{}, err
	}
	if plan == nil {
		return summary, nil
	}
	summary.Plan = plan
	observations := s.ObservationsForPlan(plan.ID)
	summary.ObservationCount = len(observations)
	summary.ReviewCount = s.ReviewCount(plan.ID)
	coverage := domain.ObservationCoverage(observations)
	for stage := range coverage {
		summary.CoveredStages = append(summary.CoveredStages, stage)
	}
	sort.Slice(summary.CoveredStages, func(i, j int) bool { return summary.CoveredStages[i] < summary.CoveredStages[j] })
	if len(observations) > 0 {
		latest := observations[len(observations)-1].CreatedAt
		summary.LatestObservationAt = &latest
	}
	summary.LatestReview = s.LatestReview(plan.ID)
	return summary, nil
}

func (s *Store) Dashboard(eventCount int) domain.Dashboard {
	items := s.ListSpecimens()
	result := domain.Dashboard{Specimens: len(items), Events: eventCount}
	for _, item := range items {
		switch item.State {
		case domain.SpecimenPreparing:
			result.Preparing++
		case domain.SpecimenAwaitingReview:
			result.AwaitingReview++
		case domain.SpecimenPreserved:
			result.Preserved++
		}
	}
	return result
}
