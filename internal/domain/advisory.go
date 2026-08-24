package domain

import (
	"sort"
	"strings"
)

type AdvisoryLevel string

const (
	AdvisoryInfo      AdvisoryLevel = "info"
	AdvisoryAttention AdvisoryLevel = "attention"
	AdvisoryHold      AdvisoryLevel = "hold"
)

type Advisory struct {
	Level   AdvisoryLevel `json:"level"`
	Code    string        `json:"code"`
	Message string        `json:"message"`
}

type PlanAdvisory struct {
	PlanID       string         `json:"plan_id"`
	SpecimenID   string         `json:"specimen_id"`
	Material     MaterialFamily `json:"material"`
	Advisories   []Advisory     `json:"advisories"`
	Codes        []string       `json:"codes"`
	Restrictions []string       `json:"restrictions"`
}

func BuildPlanAdvisory(specimen Specimen, plan Plan, observations []Observation) PlanAdvisory {
	profile, _ := ProfileForMaterial(specimen.Material)
	entries := make([]Advisory, 0, 6)
	entries = append(entries, materialAdvisories(profile, plan)...)
	entries = append(entries, observationAdvisories(profile, plan, observations)...)
	entries = append(entries, stateAdvisories(specimen, plan)...)
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].Level == entries[j].Level {
			return entries[i].Code < entries[j].Code
		}
		return advisoryRank(entries[i].Level) > advisoryRank(entries[j].Level)
	})
	return PlanAdvisory{PlanID: plan.ID, SpecimenID: specimen.ID, Material: profile.Family, Advisories: entries, Codes: AdvisoryCodes(entries), Restrictions: profile.DescribeRestrictions()}
}

func materialAdvisories(profile MaterialProfile, plan Plan) []Advisory {
	result := make([]Advisory, 0, 3)
	if profile.SensitiveToWater {
		result = append(result, Advisory{Level: AdvisoryAttention, Code: "water-sensitive", Message: "Use dry handling notes while this material is in preparation."})
	}
	if profile.RequiresStability && plan.RiskLevel == RiskHigh {
		result = append(result, Advisory{Level: AdvisoryAttention, Code: "stability-check", Message: "High-risk material requires an explicit stability observation before review."})
	}
	if !profile.SupportsTechnique(plan.Technique) {
		result = append(result, Advisory{Level: AdvisoryHold, Code: "technique-profile-mismatch", Message: "The selected technique is outside the material profile."})
	}
	return result
}

func observationAdvisories(profile MaterialProfile, plan Plan, observations []Observation) []Advisory {
	result := make([]Advisory, 0, 4)
	coverage := ObservationCoverage(observations)
	if len(observations) == 0 {
		return append(result, Advisory{Level: AdvisoryHold, Code: "no-observations", Message: "Add a cleaning observation before progressing this plan."})
	}
	if !coverage[StageCleaning] {
		result = append(result, Advisory{Level: AdvisoryHold, Code: "missing-cleaning", Message: "A cleaning observation is required for every material profile."})
	}
	if profile.RequiresStability && !hasStableObservation(observations) {
		result = append(result, Advisory{Level: AdvisoryAttention, Code: "missing-stability-language", Message: "Add a stabilizing observation that records stability evidence."})
	}
	if plan.RiskLevel != RiskLow && !coverage[StageImaging] {
		result = append(result, Advisory{Level: AdvisoryAttention, Code: "missing-imaging", Message: "Medium and high risk plans need imaging evidence."})
	}
	return result
}

func stateAdvisories(specimen Specimen, plan Plan) []Advisory {
	result := make([]Advisory, 0, 2)
	if specimen.State == SpecimenAwaitingReview && plan.State != PlanSubmitted {
		result = append(result, Advisory{Level: AdvisoryHold, Code: "state-divergence", Message: "The specimen and plan state must be reconciled before review."})
	}
	if specimen.State == SpecimenPreserved && plan.State != PlanCompleted {
		result = append(result, Advisory{Level: AdvisoryHold, Code: "completion-divergence", Message: "A preserved specimen must have a completed plan."})
	}
	if plan.State == PlanActive {
		result = append(result, Advisory{Level: AdvisoryInfo, Code: "active-plan", Message: "The plan is still accepting stage observations."})
	}
	return result
}

func hasStableObservation(items []Observation) bool {
	for _, item := range items {
		facts := InspectNote(item.Note)
		if item.Stage == StageStabilizing && facts.HasStabilityLanguage {
			return true
		}
	}
	return false
}

func advisoryRank(level AdvisoryLevel) int {
	switch level {
	case AdvisoryHold:
		return 3
	case AdvisoryAttention:
		return 2
	default:
		return 1
	}
}

func AdvisoryCodes(items []Advisory) []string {
	codes := make([]string, 0, len(items))
	for _, item := range items {
		codes = append(codes, strings.TrimSpace(item.Code))
	}
	sort.Strings(codes)
	return codes
}
