package domain

import (
	"fmt"
	"strings"
	"time"
)

type SpecimenState string

const (
	SpecimenReceived       SpecimenState = "received"
	SpecimenPreparing      SpecimenState = "preparing"
	SpecimenAwaitingReview SpecimenState = "awaiting_review"
	SpecimenPreserved      SpecimenState = "preserved"
)

type Specimen struct {
	ID          string        `json:"id"`
	CatalogCode string        `json:"catalog_code"`
	Locality    string        `json:"locality"`
	Material    string        `json:"material"`
	State       SpecimenState `json:"state"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at"`
}

func NewSpecimen(id, code, locality, material string, now time.Time) (Specimen, error) {
	item := Specimen{ID: id, CatalogCode: strings.TrimSpace(code), Locality: strings.TrimSpace(locality), Material: strings.TrimSpace(material), State: SpecimenReceived, CreatedAt: now, UpdatedAt: now}
	if err := item.Validate(); err != nil {
		return Specimen{}, err
	}
	return item, nil
}

func (s Specimen) Validate() error {
	if s.ID == "" {
		return fmt.Errorf("%w: specimen id is required", ErrInvalid)
	}
	if len(s.CatalogCode) < 3 {
		return fmt.Errorf("%w: catalog_code must be at least 3 characters", ErrInvalid)
	}
	if len(s.Locality) < 3 {
		return fmt.Errorf("%w: locality must be at least 3 characters", ErrInvalid)
	}
	if len(s.Material) < 3 {
		return fmt.Errorf("%w: material must be at least 3 characters", ErrInvalid)
	}
	return nil
}

func (s *Specimen) Transition(next SpecimenState, now time.Time) error {
	allowed := map[SpecimenState][]SpecimenState{
		SpecimenReceived:       {SpecimenPreparing},
		SpecimenPreparing:      {SpecimenAwaitingReview},
		SpecimenAwaitingReview: {SpecimenPreparing, SpecimenPreserved},
	}
	for _, candidate := range allowed[s.State] {
		if candidate == next {
			s.State = next
			s.UpdatedAt = now
			return nil
		}
	}
	return fmt.Errorf("%w: specimen %s cannot move from %s to %s", ErrInvalidState, s.ID, s.State, next)
}
