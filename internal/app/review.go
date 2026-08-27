package app

import (
	"context"
	"example.com/paleo-prep-campaign/internal/domain"
)

type ReviewInput struct {
	Reviewer string                `json:"reviewer"`
	Decision domain.ReviewDecision `json:"decision"`
	Comment  string                `json:"comment"`
}

func (s *Service) ReviewPlan(ctx context.Context, planID string, input ReviewInput) (domain.Review, error) {
	if err := ctx.Err(); err != nil {
		return domain.Review{}, err
	}
	plan, err := s.store.GetPlan(planID)
	if err != nil {
		return domain.Review{}, err
	}
	if err := domain.ValidateReviewablePlan(plan, s.store.ObservationsForPlan(planID)); err != nil {
		return domain.Review{}, err
	}
	specimen, err := s.store.GetSpecimen(plan.SpecimenID)
	if err != nil {
		return domain.Review{}, err
	}
	now := s.clock.Now()
	review, err := domain.NewReview(s.ids.Next("rv"), planID, input.Reviewer, input.Decision, input.Comment, now)
	if err != nil {
		return domain.Review{}, err
	}
	if input.Decision == domain.ReviewApproved {
		if err := plan.Transition(domain.PlanCompleted, now); err != nil {
			return domain.Review{}, err
		}
		if err := specimen.Transition(domain.SpecimenPreserved, now); err != nil {
			return domain.Review{}, err
		}
	} else {
		if err := plan.Transition(domain.PlanActive, now); err != nil {
			return domain.Review{}, err
		}
		if err := specimen.Transition(domain.SpecimenPreparing, now); err != nil {
			return domain.Review{}, err
		}
	}
	if err := s.store.AppendReview(review); err != nil {
		return domain.Review{}, err
	}
	if err := s.store.UpdatePlan(plan); err != nil {
		return domain.Review{}, err
	}
	if err := s.store.UpdateSpecimen(specimen); err != nil {
		return domain.Review{}, err
	}
	s.discardChecklist(specimen.ID)
	s.discardReadiness(plan.ID)
	if err := s.publish(ctx, string(domain.EventReviewRecorded), specimen.ID, plan.ID); err != nil {
		return domain.Review{}, err
	}
	return review, nil
}
