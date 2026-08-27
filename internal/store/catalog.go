package store

import (
	"example.com/paleo-prep-campaign/internal/domain"
	"sort"
)

func (s *Store) ListSpecimensByState(state domain.SpecimenState) []domain.Specimen {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]domain.Specimen, 0)
	for _, item := range s.specimens {
		if state == "" || item.State == state {
			result = append(result, item)
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].CreatedAt.Before(result[j].CreatedAt) })
	return result
}
