package domain

import (
	"fmt"
	"sort"
)

type ChecklistStatus string

const (
	ChecklistReady   ChecklistStatus = "ready"
	ChecklistWaiting ChecklistStatus = "waiting"
	ChecklistBlocked ChecklistStatus = "blocked"
)

type ChecklistItem struct {
	Key    string          `json:"key"`
	Status ChecklistStatus `json:"status"`
	Detail string          `json:"detail"`
}

type ConservationChecklist struct {
	SpecimenID string          `json:"specimen_id"`
	PlanID     string          `json:"plan_id"`
	Overall    ChecklistStatus `json:"overall"`
	Items      []ChecklistItem `json:"items"`
}

func BuildConservationChecklist(specimen Specimen, plan Plan, observations []Observation, review *Review) ConservationChecklist {
	items := []ChecklistItem{
		catalogChecklistItem(specimen),
		techniqueChecklistItem(specimen, plan),
		observationChecklistItem(plan, observations),
		stateChecklistItem(specimen, plan),
		reviewChecklistItem(plan, review),
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Key < items[j].Key })
	return ConservationChecklist{SpecimenID: specimen.ID, PlanID: plan.ID, Overall: checklistOverall(items), Items: items}
}

func catalogChecklistItem(specimen Specimen) ChecklistItem {
	if specimen.CatalogCode == "" || specimen.Locality == "" {
		return ChecklistItem{Key: "catalog", Status: ChecklistBlocked, Detail: "The specimen must retain a catalog code and locality."}
	}
	return ChecklistItem{Key: "catalog", Status: ChecklistReady, Detail: fmt.Sprintf("Catalog %s is attached to the specimen.", specimen.CatalogCode)}
}

func techniqueChecklistItem(specimen Specimen, plan Plan) ChecklistItem {
	if err := ValidateTechniqueForMaterial(specimen.Material, plan.Technique); err != nil {
		return ChecklistItem{Key: "technique", Status: ChecklistBlocked, Detail: err.Error()}
	}
	profile, _ := ProfileForMaterial(specimen.Material)
	if plan.RiskLevel == RiskHigh && profile.RequiresStability {
		return ChecklistItem{Key: "technique", Status: ChecklistWaiting, Detail: "The selected technique is accepted; record stability evidence before approval."}
	}
	return ChecklistItem{Key: "technique", Status: ChecklistReady, Detail: "The selected technique matches the material profile."}
}

func observationChecklistItem(plan Plan, observations []Observation) ChecklistItem {
	readiness := RubricForPlan(plan).Assess(observations)
	if readiness.Ready {
		return ChecklistItem{Key: "observations", Status: ChecklistReady, Detail: "Required stage evidence is present."}
	}
	if len(observations) == 0 {
		return ChecklistItem{Key: "observations", Status: ChecklistBlocked, Detail: "No stage observations have been recorded."}
	}
	return ChecklistItem{Key: "observations", Status: ChecklistWaiting, Detail: fmt.Sprintf("Additional evidence is needed: %v", readiness.Missing)}
}

func stateChecklistItem(specimen Specimen, plan Plan) ChecklistItem {
	switch {
	case specimen.State == SpecimenReceived && plan.State == PlanActive:
		return ChecklistItem{Key: "state", Status: ChecklistBlocked, Detail: "An active plan requires the specimen to be preparing."}
	case specimen.State == SpecimenPreparing && plan.State == PlanActive:
		return ChecklistItem{Key: "state", Status: ChecklistReady, Detail: "Specimen and plan are in active preparation."}
	case specimen.State == SpecimenAwaitingReview && plan.State == PlanSubmitted:
		return ChecklistItem{Key: "state", Status: ChecklistReady, Detail: "The plan is ready for reviewer action."}
	case specimen.State == SpecimenPreserved && plan.State == PlanCompleted:
		return ChecklistItem{Key: "state", Status: ChecklistReady, Detail: "The preservation state is complete."}
	default:
		return ChecklistItem{Key: "state", Status: ChecklistWaiting, Detail: "The state pair is transitioning or needs attention."}
	}
}

func reviewChecklistItem(plan Plan, review *Review) ChecklistItem {
	if plan.State == PlanCompleted && review != nil && review.Decision == ReviewApproved {
		return ChecklistItem{Key: "review", Status: ChecklistReady, Detail: "A reviewer approved the completed plan."}
	}
	if plan.State == PlanSubmitted && review == nil {
		return ChecklistItem{Key: "review", Status: ChecklistWaiting, Detail: "A submitted plan is waiting for a reviewer."}
	}
	if review != nil && review.Decision == ReviewReturned {
		return ChecklistItem{Key: "review", Status: ChecklistWaiting, Detail: "The reviewer requested additional preparation evidence."}
	}
	return ChecklistItem{Key: "review", Status: ChecklistWaiting, Detail: "Review becomes available after plan submission."}
}

func checklistOverall(items []ChecklistItem) ChecklistStatus {
	current := ChecklistReady
	for _, item := range items {
		if item.Status == ChecklistBlocked {
			return ChecklistBlocked
		}
		if item.Status == ChecklistWaiting {
			current = ChecklistWaiting
		}
	}
	return current
}
