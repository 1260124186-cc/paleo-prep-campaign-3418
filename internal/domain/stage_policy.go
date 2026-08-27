package domain

import (
	"fmt"
	"sort"
)

type StagePolicy struct {
	RequiredFirst       ObservationStage
	RequiredFinal       ObservationStage
	AllowRepeatedStages bool
}

func PolicyForRisk(risk RiskLevel) StagePolicy {
	switch risk {
	case RiskHigh:
		return StagePolicy{RequiredFirst: StageCleaning, RequiredFinal: StageImaging, AllowRepeatedStages: true}
	case RiskMedium:
		return StagePolicy{RequiredFirst: StageCleaning, RequiredFinal: StageImaging, AllowRepeatedStages: true}
	default:
		return StagePolicy{RequiredFirst: StageCleaning, RequiredFinal: StageStabilizing, AllowRepeatedStages: true}
	}
}

func ValidateObservationForPlan(plan Plan, existing []Observation, item Observation) error {
	if !plan.AcceptsObservations() {
		return fmt.Errorf("%w: plan %s is not active", ErrInvalidState, plan.ID)
	}
	policy := PolicyForRisk(plan.RiskLevel)
	if len(existing) == 0 && item.Stage != policy.RequiredFirst {
		return fmt.Errorf("%w: first observation for %s must use %s", ErrInvalid, plan.ID, policy.RequiredFirst)
	}
	if !policy.AllowRepeatedStages {
		for _, previous := range existing {
			if previous.Stage == item.Stage {
				return fmt.Errorf("%w: repeated stage %s is not accepted", ErrConflict, item.Stage)
			}
		}
	}
	return nil
}

func SubmissionReadiness(plan Plan, items []Observation) []string {
	policy := PolicyForRisk(plan.RiskLevel)
	coverage := ObservationCoverage(items)
	missing := make([]string, 0, 3)
	if !coverage[StageCleaning] {
		missing = append(missing, string(StageCleaning))
	}
	if !coverage[policy.RequiredFinal] {
		missing = append(missing, string(policy.RequiredFinal))
	}
	if plan.RiskLevel == RiskHigh && len(items) < 3 {
		missing = append(missing, "high-risk-third-observation")
	}
	sort.Strings(missing)
	return missing
}

func ValidateSubmissionReadiness(plan Plan, items []Observation) error {
	if err := CanSubmitPlan(plan, items); err != nil {
		return err
	}
	if missing := SubmissionReadiness(plan, items); len(missing) > 0 {
		return fmt.Errorf("%w: plan %s lacks %v", ErrObservationMissing, plan.ID, missing)
	}
	return nil
}
