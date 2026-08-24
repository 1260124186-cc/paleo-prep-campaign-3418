package app

import (
	"context"
	"testing"
	"time"

	"example.com/paleo-prep-campaign/internal/clock"
	"example.com/paleo-prep-campaign/internal/domain"
	"example.com/paleo-prep-campaign/internal/ids"
	"example.com/paleo-prep-campaign/internal/metrics"
	"example.com/paleo-prep-campaign/internal/notify"
	"example.com/paleo-prep-campaign/internal/store"
)

func TestRegressionReviewKeepsStateWithReviewedPlansSpecimen(t *testing.T) {
	service := New(store.New(), ids.NewGenerator(), clock.Fixed{Value: time.Date(2026, 8, 24, 14, 0, 0, 0, time.UTC)}, notify.NewDispatcher(), metrics.New())
	bone, err := service.ReceiveSpecimen(context.Background(), ReceiveInput{CatalogCode: "BN-411", Locality: "North Ridge", Material: "bone"})
	if err != nil {
		t.Fatal(err)
	}
	amber, err := service.ReceiveSpecimen(context.Background(), ReceiveInput{CatalogCode: "AM-411", Locality: "Resin Ridge", Material: "amber"})
	if err != nil {
		t.Fatal(err)
	}
	plan, err := service.CreatePlan(context.Background(), bone.ID, PlanInput{Technique: "dry-brushing", RiskLevel: domain.RiskLow})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.CreatePlan(context.Background(), amber.ID, PlanInput{Technique: "micro-cleaning", RiskLevel: domain.RiskLow}); err != nil {
		t.Fatal(err)
	}
	for _, input := range []ObservationInput{
		{Stage: domain.StageCleaning, Note: "dry cleaning completed", Observer: "Li"},
		{Stage: domain.StageStabilizing, Note: "stability verified for prepared surface", Observer: "Li"},
	} {
		if _, err := service.AddObservation(context.Background(), plan.ID, input); err != nil {
			t.Fatalf("add observation: %v", err)
		}
	}
	if _, err := service.SubmitPlan(context.Background(), plan.ID); err != nil {
		t.Fatalf("submit plan: %v", err)
	}
	if _, err := service.ReviewPlan(context.Background(), plan.ID, ReviewInput{Reviewer: "Xu", Decision: domain.ReviewApproved, Comment: "Evidence is complete."}); err != nil {
		t.Fatalf("review plan: %v", err)
	}
	boneSummary, err := service.GetSummary(context.Background(), bone.ID)
	if err != nil {
		t.Fatal(err)
	}
	amberSummary, err := service.GetSummary(context.Background(), amber.ID)
	if err != nil {
		t.Fatal(err)
	}
	if boneSummary.Specimen.State != domain.SpecimenPreserved || boneSummary.Plan == nil || boneSummary.Plan.State != domain.PlanCompleted {
		t.Fatalf("reviewed plan state=%#v", boneSummary)
	}
	if amberSummary.Specimen.State != domain.SpecimenPreparing {
		t.Fatalf("unrelated specimen state=%s, want preparing", amberSummary.Specimen.State)
	}
}
