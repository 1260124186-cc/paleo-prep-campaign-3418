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

func newService() *Service {
	return New(store.New(), ids.NewGenerator(), clock.Fixed{Value: time.Date(2026, 8, 24, 9, 0, 0, 0, time.UTC)}, notify.NewDispatcher(), metrics.New())
}

func TestReceiveAndCreatePlan(t *testing.T) {
	service := newService()
	item, err := service.ReceiveSpecimen(context.Background(), ReceiveInput{CatalogCode: "PC-101", Locality: "North Ridge", Material: "shale"})
	if err != nil {
		t.Fatalf("receive specimen: %v", err)
	}
	plan, err := service.CreatePlan(context.Background(), item.ID, PlanInput{Technique: "micro-cleaning", RiskLevel: domain.RiskMedium})
	if err != nil {
		t.Fatalf("create plan: %v", err)
	}
	if plan.State != domain.PlanActive {
		t.Fatalf("plan state = %s, want active", plan.State)
	}
	summary, err := service.GetSummary(context.Background(), item.ID)
	if err != nil {
		t.Fatalf("get summary: %v", err)
	}
	if summary.Specimen.State != domain.SpecimenPreparing || summary.Plan == nil {
		t.Fatalf("unexpected summary %#v", summary)
	}
}

func TestSubmitAndApprovePlan(t *testing.T) {
	service := newService()
	item, err := service.ReceiveSpecimen(context.Background(), ReceiveInput{CatalogCode: "PC-102", Locality: "South Shelf", Material: "limestone"})
	if err != nil {
		t.Fatal(err)
	}
	plan, err := service.CreatePlan(context.Background(), item.ID, PlanInput{Technique: "micro-cleaning", RiskLevel: domain.RiskMedium})
	if err != nil {
		t.Fatal(err)
	}
	for _, input := range []ObservationInput{
		{Stage: domain.StageCleaning, Note: "matrix remains stable during gentle cleaning", Observer: "Li"},
		{Stage: domain.StageImaging, Note: "imaging evidence confirms edge continuity", Observer: "Li"},
	} {
		if _, err := service.AddObservation(context.Background(), plan.ID, input); err != nil {
			t.Fatalf("add observation: %v", err)
		}
	}
	if _, err := service.SubmitPlan(context.Background(), plan.ID); err != nil {
		t.Fatalf("submit plan: %v", err)
	}
	if _, err := service.ReviewPlan(context.Background(), plan.ID, ReviewInput{Reviewer: "Xu", Decision: domain.ReviewApproved, Comment: "Evidence is complete."}); err != nil {
		t.Fatalf("approve plan: %v", err)
	}
	summary, err := service.GetSummary(context.Background(), item.ID)
	if err != nil {
		t.Fatal(err)
	}
	if summary.Specimen.State != domain.SpecimenPreserved || summary.Plan.State != domain.PlanCompleted || summary.ReviewCount != 1 {
		t.Fatalf("completion state mismatch: %#v", summary)
	}
}

func TestPlanReadinessExplainsMissingImaging(t *testing.T) {
	service := newService()
	item, err := service.ReceiveSpecimen(context.Background(), ReceiveInput{CatalogCode: "PC-103", Locality: "West Bluff", Material: "amber"})
	if err != nil {
		t.Fatal(err)
	}
	plan, err := service.CreatePlan(context.Background(), item.ID, PlanInput{Technique: "micro-cleaning", RiskLevel: domain.RiskHigh})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.AddObservation(context.Background(), plan.ID, ObservationInput{Stage: domain.StageCleaning, Note: "surface remains stable after dry cleaning", Observer: "Yu"}); err != nil {
		t.Fatal(err)
	}
	readiness, err := service.PlanReadiness(context.Background(), plan.ID)
	if err != nil {
		t.Fatal(err)
	}
	if readiness.Ready || readiness.Progress.Percent != 33 {
		t.Fatalf("unexpected readiness: %#v", readiness)
	}
}
