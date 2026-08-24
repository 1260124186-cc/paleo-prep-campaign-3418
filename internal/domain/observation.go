package domain

import (
	"fmt"
	"strings"
	"time"
)

type ObservationStage string

const (
	StageCleaning    ObservationStage = "cleaning"
	StageStabilizing ObservationStage = "stabilizing"
	StageImaging     ObservationStage = "imaging"
)

type Observation struct {
	ID        string           `json:"id"`
	PlanID    string           `json:"plan_id"`
	Stage     ObservationStage `json:"stage"`
	Note      string           `json:"note"`
	Observer  string           `json:"observer"`
	CreatedAt time.Time        `json:"created_at"`
}

func NewObservation(id, planID string, stage ObservationStage, note, observer string, now time.Time) (Observation, error) {
	o := Observation{ID: id, PlanID: strings.TrimSpace(planID), Stage: stage, Note: strings.TrimSpace(note), Observer: strings.TrimSpace(observer), CreatedAt: now}
	if err := o.Validate(); err != nil {
		return Observation{}, err
	}
	return o, nil
}

func (o Observation) Validate() error {
	if o.ID == "" || o.PlanID == "" {
		return fmt.Errorf("%w: observation and plan ids are required", ErrInvalid)
	}
	if o.Stage != StageCleaning && o.Stage != StageStabilizing && o.Stage != StageImaging {
		return fmt.Errorf("%w: stage %q is unsupported", ErrInvalid, o.Stage)
	}
	if len(o.Note) < 8 || len(o.Note) > 800 {
		return fmt.Errorf("%w: note must contain 8 to 800 characters", ErrInvalid)
	}
	if len(o.Observer) < 2 {
		return fmt.Errorf("%w: observer must be present", ErrInvalid)
	}
	return nil
}

func ObservationCoverage(items []Observation) map[ObservationStage]bool {
	coverage := make(map[ObservationStage]bool)
	for _, item := range items {
		coverage[item.Stage] = true
	}
	return coverage
}

func HasMinimumCoverage(items []Observation) bool { return len(ObservationCoverage(items)) >= 2 }
