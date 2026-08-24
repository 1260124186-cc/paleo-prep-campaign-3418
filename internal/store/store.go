package store

import (
	"example.com/paleo-prep-campaign/internal/domain"
	"sync"
)

type Store struct {
	mu              sync.RWMutex
	specimens       map[string]domain.Specimen
	specimensByCode map[string]string
	plans           map[string]domain.Plan
	plansBySpecimen map[string][]string
	observations    map[string][]domain.Observation
	reviews         map[string][]domain.Review
}

func New() *Store {
	return &Store{specimens: make(map[string]domain.Specimen), specimensByCode: make(map[string]string), plans: make(map[string]domain.Plan), plansBySpecimen: make(map[string][]string), observations: make(map[string][]domain.Observation), reviews: make(map[string][]domain.Review)}
}
