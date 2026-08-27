package store

import (
	"example.com/paleo-prep-campaign/internal/domain"
	"sort"
)

type PlanActivity struct {
	PlanID           string           `json:"plan_id"`
	SpecimenID       string           `json:"specimen_id"`
	ObservationCount int              `json:"observation_count"`
	ReviewCount      int              `json:"review_count"`
	State            domain.PlanState `json:"state"`
}

func (s *Store) ActivitySnapshot() []PlanActivity {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]PlanActivity, 0, len(s.plans))
	for _, plan := range s.plans {
		result = append(result, PlanActivity{PlanID: plan.ID, SpecimenID: plan.SpecimenID, ObservationCount: len(s.observations[plan.ID]), ReviewCount: len(s.reviews[plan.ID]), State: plan.State})
	}
	sort.Slice(result, func(i, j int) bool { return result[i].PlanID < result[j].PlanID })
	return result
}
