package domain

import "sort"

type Progress struct {
	CurrentStage ObservationStage   `json:"current_stage"`
	Completed    []ObservationStage `json:"completed"`
	Remaining    []ObservationStage `json:"remaining"`
	Percent      int                `json:"percent"`
}

func CalculateProgress(plan Plan, observations []Observation) Progress {
	sequence := requiredSequence(plan)
	coverage := ObservationCoverage(observations)
	completed := make([]ObservationStage, 0, len(sequence))
	remaining := make([]ObservationStage, 0, len(sequence))
	for _, stage := range sequence {
		if coverage[stage] {
			completed = append(completed, stage)
		} else {
			remaining = append(remaining, stage)
		}
	}
	percent := 0
	if len(sequence) > 0 {
		percent = len(completed) * 100 / len(sequence)
	}
	current := ObservationStage("")
	if len(observations) > 0 {
		current = observations[len(observations)-1].Stage
	}
	return Progress{CurrentStage: current, Completed: StableStagesFromCoverage(completed), Remaining: remaining, Percent: percent}
}

func requiredSequence(plan Plan) []ObservationStage {
	sequence := []ObservationStage{StageCleaning, StageStabilizing}
	if plan.RiskLevel != RiskLow {
		sequence = append(sequence, StageImaging)
	}
	return sequence
}

func StableStagesFromCoverage(items []ObservationStage) []ObservationStage {
	result := append([]ObservationStage(nil), items...)
	sort.SliceStable(result, func(i, j int) bool { return result[i] < result[j] })
	return result
}

// PhaseWindowLifecycle records the derived lifecycle flags exposed alongside a window view.
type PhaseWindowLifecycle struct {
	PlanID      string
	ActiveLabel string
	Completed   bool
	Pending     bool
}

// DescribePhaseWindowLifecycle derives the label used when a phase-window view has no active stage.
func DescribePhaseWindowLifecycle(set PhaseWindowSet, active *PhaseWindow) PhaseWindowLifecycle {
	return PhaseWindowLifecycle{
		PlanID:      set.PlanID,
		ActiveLabel: ActiveWindowLabel(active),
		Completed:   IsPhaseComplete(set),
		Pending:     HasPendingPhase(set),
	}
}

// ActiveWindowLabel gives a phase view a stable current-stage label.
func ActiveWindowLabel(window *PhaseWindow) string {
	return string(window.Stage)
}
