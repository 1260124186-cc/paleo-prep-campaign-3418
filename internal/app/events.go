package app

import (
	"example.com/paleo-prep-campaign/internal/domain"
	"time"
)

func eventFor(kind, specimenID, planID string, at time.Time) domain.Event {
	return domain.Event{Kind: domain.EventKind(kind), SpecimenID: specimenID, PlanID: planID, At: at}
}
