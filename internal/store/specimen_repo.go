package store

import (
	"example.com/paleo-prep-campaign/internal/domain"
	"fmt"
	"strings"
)

func (s *Store) CreateSpecimen(item domain.Specimen) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := strings.ToLower(item.CatalogCode)
	if _, exists := s.specimensByCode[key]; exists {
		return fmt.Errorf("%w: catalog code %s already exists", domain.ErrConflict, item.CatalogCode)
	}
	s.specimens[item.ID] = item
	s.specimensByCode[key] = item.ID
	return nil
}

func (s *Store) GetSpecimen(id string) (domain.Specimen, error) {
	if id == "" {
		return domain.Specimen{}, fmt.Errorf("%w: specimen id is empty", domain.ErrInvalid)
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	item, exists := s.specimens[id]
	if !exists {
		return domain.Specimen{}, fmt.Errorf("%w: specimen %s", domain.ErrNotFound, id)
	}
	return item, nil
}

func (s *Store) UpdateSpecimen(item domain.Specimen) error {
	if err := item.Validate(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	prior, exists := s.specimens[item.ID]
	if !exists {
		return fmt.Errorf("%w: specimen %s", domain.ErrNotFound, item.ID)
	}
	if prior.CatalogCode != item.CatalogCode {
		return fmt.Errorf("%w: catalog code cannot change", domain.ErrInvalidState)
	}
	s.specimens[item.ID] = item
	return nil
}

func (s *Store) ListSpecimens() []domain.Specimen {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]domain.Specimen, 0, len(s.specimens))
	for _, item := range s.specimens {
		result = append(result, item)
	}
	return result
}
