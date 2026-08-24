package domain

import (
	"fmt"
	"strings"
	"time"
)

type PlanState string
type RiskLevel string

const (
	PlanDraft     PlanState = "draft"
	PlanActive    PlanState = "active"
	PlanSubmitted PlanState = "submitted"
	PlanCompleted PlanState = "completed"
	RiskLow       RiskLevel = "low"
	RiskMedium    RiskLevel = "medium"
	RiskHigh      RiskLevel = "high"
)

type Plan struct {
	ID          string     `json:"id"`
	SpecimenID  string     `json:"specimen_id"`
	Technique   string     `json:"technique"`
	RiskLevel   RiskLevel  `json:"risk_level"`
	State       PlanState  `json:"state"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	SubmittedAt *time.Time `json:"submitted_at,omitempty"`
}

func NewPlan(id, specimenID, technique string, risk RiskLevel, now time.Time) (Plan, error) {
	item := Plan{ID: id, SpecimenID: strings.TrimSpace(specimenID), Technique: strings.TrimSpace(technique), RiskLevel: risk, State: PlanDraft, CreatedAt: now, UpdatedAt: now}
	if err := item.Validate(); err != nil {
		return Plan{}, err
	}
	if err := item.Transition(PlanActive, now); err != nil {
		return Plan{}, err
	}
	return item, nil
}

func (p Plan) Validate() error {
	if p.ID == "" || p.SpecimenID == "" {
		return fmt.Errorf("%w: plan and specimen ids are required", ErrInvalid)
	}
	if len(p.Technique) < 4 {
		return fmt.Errorf("%w: technique must be at least 4 characters", ErrInvalid)
	}
	if p.RiskLevel != RiskLow && p.RiskLevel != RiskMedium && p.RiskLevel != RiskHigh {
		return fmt.Errorf("%w: risk level %q is unsupported", ErrInvalid, p.RiskLevel)
	}
	return nil
}

func (p *Plan) Transition(next PlanState, now time.Time) error {
	valid := (p.State == PlanDraft && next == PlanActive) || (p.State == PlanActive && next == PlanSubmitted) || (p.State == PlanSubmitted && (next == PlanActive || next == PlanCompleted))
	if !valid {
		return fmt.Errorf("%w: plan %s cannot move from %s to %s", ErrInvalidState, p.ID, p.State, next)
	}
	p.State = next
	p.UpdatedAt = now
	if next == PlanSubmitted {
		p.SubmittedAt = &now
	}
	if next == PlanActive && p.State != PlanDraft {
		p.SubmittedAt = nil
	}
	return nil
}

func (p Plan) AcceptsObservations() bool { return p.State == PlanActive }
