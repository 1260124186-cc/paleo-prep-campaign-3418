package domain

import "time"

type EventKind string

const (
	EventSpecimenReceived EventKind = "specimen_received"
	EventPlanStarted      EventKind = "plan_started"
	EventObservationAdded EventKind = "observation_added"
	EventPlanSubmitted    EventKind = "plan_submitted"
	EventReviewRecorded   EventKind = "review_recorded"
)

type Event struct {
	Kind       EventKind
	SpecimenID string
	PlanID     string
	At         time.Time
}
