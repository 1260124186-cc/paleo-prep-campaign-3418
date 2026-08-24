package domain

import (
	"fmt"
	"strings"
	"time"
)

type ReviewDecision string

const (
	ReviewApproved ReviewDecision = "approved"
	ReviewReturned ReviewDecision = "returned"
)

type Review struct {
	ID        string         `json:"id"`
	PlanID    string         `json:"plan_id"`
	Reviewer  string         `json:"reviewer"`
	Decision  ReviewDecision `json:"decision"`
	Comment   string         `json:"comment"`
	CreatedAt time.Time      `json:"created_at"`
}

func NewReview(id, planID, reviewer string, decision ReviewDecision, comment string, now time.Time) (Review, error) {
	r := Review{ID: id, PlanID: strings.TrimSpace(planID), Reviewer: strings.TrimSpace(reviewer), Decision: decision, Comment: strings.TrimSpace(comment), CreatedAt: now}
	if err := r.Validate(); err != nil {
		return Review{}, err
	}
	return r, nil
}

func (r Review) Validate() error {
	if r.ID == "" || r.PlanID == "" {
		return fmt.Errorf("%w: review and plan ids are required", ErrInvalid)
	}
	if len(r.Reviewer) < 2 {
		return fmt.Errorf("%w: reviewer must be present", ErrInvalid)
	}
	if r.Decision != ReviewApproved && r.Decision != ReviewReturned {
		return fmt.Errorf("%w: unsupported review decision", ErrInvalid)
	}
	if len(r.Comment) < 5 {
		return fmt.Errorf("%w: review comment must be at least 5 characters", ErrInvalid)
	}
	return nil
}
