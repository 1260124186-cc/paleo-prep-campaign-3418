package domain

import (
	"fmt"
	"sort"
)

type ReviewRubric struct {
	RiskLevel           RiskLevel          `json:"risk_level"`
	RequiredStages      []ObservationStage `json:"required_stages"`
	MinimumObservations int                `json:"minimum_observations"`
	RequiresImaging     bool               `json:"requires_imaging"`
}

type RubricResult struct {
	Ready    bool               `json:"ready"`
	Missing  []string           `json:"missing"`
	Observed []ObservationStage `json:"observed"`
}

func RubricForPlan(plan Plan) ReviewRubric {
	rubric := ReviewRubric{RiskLevel: plan.RiskLevel, RequiredStages: []ObservationStage{StageCleaning, StageStabilizing}, MinimumObservations: 2}
	if plan.RiskLevel == RiskHigh {
		rubric.RequiredStages = []ObservationStage{StageCleaning, StageStabilizing, StageImaging}
		rubric.MinimumObservations = 3
		rubric.RequiresImaging = true
	}
	if plan.RiskLevel == RiskMedium {
		rubric.RequiredStages = []ObservationStage{StageCleaning, StageImaging}
		rubric.RequiresImaging = true
	}
	return rubric
}

func (r ReviewRubric) Assess(items []Observation) RubricResult {
	coverage := ObservationCoverage(items)
	observed := make([]ObservationStage, 0, len(coverage))
	for stage := range coverage {
		observed = append(observed, stage)
	}
	sort.Slice(observed, func(i, j int) bool { return observed[i] < observed[j] })
	missing := make([]string, 0, 3)
	if len(items) < r.MinimumObservations {
		missing = append(missing, fmt.Sprintf("at-least-%d-observations", r.MinimumObservations))
	}
	for _, stage := range r.RequiredStages {
		if !coverage[stage] {
			missing = append(missing, string(stage))
		}
	}
	if r.RequiresImaging && !coverage[StageImaging] {
		missing = append(missing, "imaging-evidence")
	}
	sort.Strings(missing)
	return RubricResult{Ready: len(missing) == 0, Missing: missing, Observed: observed}
}

func ValidateReviewablePlan(plan Plan, items []Observation) error {
	if err := CanReviewPlan(plan); err != nil {
		return err
	}
	result := RubricForPlan(plan).Assess(items)
	if !result.Ready {
		return fmt.Errorf("%w: plan %s is incomplete for review: %v", ErrObservationMissing, plan.ID, result.Missing)
	}
	return nil
}
