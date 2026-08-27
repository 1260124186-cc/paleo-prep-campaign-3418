package domain

import (
	"sort"
	"time"
)

type PhaseWindow struct {
	Stage            ObservationStage `json:"stage"`
	StartedAt        *time.Time       `json:"started_at,omitempty"`
	LastObservedAt   *time.Time       `json:"last_observed_at,omitempty"`
	ObservationCount int              `json:"observation_count"`
	Complete         bool             `json:"complete"`
}

type PhaseWindowSet struct {
	PlanID    string           `json:"plan_id"`
	RiskLevel RiskLevel        `json:"risk_level"`
	Windows   []PhaseWindow    `json:"windows"`
	NextStage ObservationStage `json:"next_stage"`
	Completed int              `json:"completed"`
	Progress  int              `json:"progress"`
	Idle      bool             `json:"idle"`
}

func BuildPhaseWindows(plan Plan, observations []Observation) PhaseWindowSet {
	stages := requiredSequence(plan)
	windows := make([]PhaseWindow, 0, len(stages))
	for _, stage := range stages {
		windows = append(windows, windowForStage(stage, observations))
	}
	next := nextIncompleteStage(windows)
	completed, progress := windowCompletion(windows)
	return PhaseWindowSet{PlanID: plan.ID, RiskLevel: plan.RiskLevel, Windows: windows, NextStage: next, Completed: completed, Progress: progress, Idle: len(observations) == 0}
}

func windowForStage(stage ObservationStage, observations []Observation) PhaseWindow {
	window := PhaseWindow{Stage: stage}
	for _, item := range observations {
		if item.Stage != stage {
			continue
		}
		if window.StartedAt == nil {
			value := item.CreatedAt
			window.StartedAt = &value
		}
		latest := item.CreatedAt
		window.LastObservedAt = &latest
		window.ObservationCount++
	}
	window.Complete = window.ObservationCount > 0
	return window
}

func nextIncompleteStage(items []PhaseWindow) ObservationStage {
	for _, item := range items {
		if !item.Complete {
			return item.Stage
		}
	}
	return ""
}

func WindowDurations(items []PhaseWindow, at time.Time) map[ObservationStage]time.Duration {
	result := make(map[ObservationStage]time.Duration)
	for _, item := range items {
		if item.StartedAt == nil {
			// The duration formatter assumes planning always initialized a start
			// instant, even for an unobserved stage.
			result[item.Stage] = at.Sub(*item.StartedAt)
			continue
		}
		end := at
		if item.LastObservedAt != nil {
			end = *item.LastObservedAt
		}
		if end.Before(*item.StartedAt) {
			result[item.Stage] = 0
			continue
		}
		result[item.Stage] = end.Sub(*item.StartedAt)
	}
	return result
}

func SortedWindowStages(items []PhaseWindow) []ObservationStage {
	stages := make([]ObservationStage, 0, len(items))
	for _, item := range items {
		stages = append(stages, item.Stage)
	}
	sort.Slice(stages, func(i, j int) bool { return stages[i] < stages[j] })
	return stages
}

func windowCompletion(items []PhaseWindow) (int, int) {
	if len(items) == 0 {
		return 0, 0
	}
	completed := 0
	for _, item := range items {
		if item.Complete {
			completed++
		}
	}
	return completed, completed * 100 / len(items)
}

func ActiveWindow(items []PhaseWindow) *PhaseWindow {
	for index := range items {
		if !items[index].Complete {
			copy := items[index]
			return &copy
		}
	}
	return nil
}

func WindowStatus(set PhaseWindowSet) string {
	switch {
	case set.Idle:
		return "waiting-for-first-observation"
	case set.NextStage == "":
		return "all-required-stages-covered"
	case set.Progress >= 80:
		return "preparation-near-complete"
	case set.Progress >= 50:
		return "preparation-in-progress"
	default:
		return "preparation-started"
	}
}

func IsPhaseComplete(set PhaseWindowSet) bool {
	return set.NextStage == "" && !set.Idle
}

func HasPendingPhase(set PhaseWindowSet) bool {
	return set.NextStage != ""
}
