package domain

import (
	"sort"
	"time"
)

type TimelineEntry struct {
	Kind   string    `json:"kind"`
	At     time.Time `json:"at"`
	Detail string    `json:"detail"`
}

func BuildTimeline(specimen Specimen, plan *Plan, observations []Observation, review *Review) []TimelineEntry {
	entries := []TimelineEntry{{Kind: "specimen_received", At: specimen.CreatedAt, Detail: specimen.CatalogCode}}
	if plan != nil {
		entries = append(entries, TimelineEntry{Kind: "plan_started", At: plan.CreatedAt, Detail: plan.Technique})
		if plan.SubmittedAt != nil {
			entries = append(entries, TimelineEntry{Kind: "plan_submitted", At: *plan.SubmittedAt, Detail: string(plan.RiskLevel)})
		}
	}
	for _, item := range observations {
		entries = append(entries, TimelineEntry{Kind: "observation_added", At: item.CreatedAt, Detail: string(item.Stage)})
	}
	if review != nil {
		entries = append(entries, TimelineEntry{Kind: "review_recorded", At: review.CreatedAt, Detail: string(review.Decision)})
	}
	sort.SliceStable(entries, func(i, j int) bool { return entries[i].At.Before(entries[j].At) })
	return entries
}
