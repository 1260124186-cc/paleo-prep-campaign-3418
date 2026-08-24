package domain

import "fmt"

func CanCreatePlan(specimen Specimen, openPlan bool) error {
	if specimen.State != SpecimenReceived {
		return fmt.Errorf("%w: specimen %s is not ready for a plan", ErrInvalidState, specimen.ID)
	}
	if openPlan {
		return fmt.Errorf("%w: specimen %s already has an active plan", ErrConflict, specimen.ID)
	}
	return nil
}

func CanSubmitPlan(plan Plan, observations []Observation) error {
	if plan.State != PlanActive {
		return fmt.Errorf("%w: plan %s is not active", ErrInvalidState, plan.ID)
	}
	if !HasMinimumCoverage(observations) {
		return fmt.Errorf("%w: plan %s needs observations from two stages", ErrObservationMissing, plan.ID)
	}
	return nil
}

func CanReviewPlan(plan Plan) error {
	if plan.State != PlanSubmitted {
		return fmt.Errorf("%w: plan %s is not submitted", ErrInvalidState, plan.ID)
	}
	return nil
}
