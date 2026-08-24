package app

import (
    "context"
    "testing"

    "example.com/paleo-prep-campaign/internal/domain"
)

func TestRegressionCancelledReceiveDoesNotPersistSpecimen(t *testing.T) {
    service := newService()
    ctx, cancel := context.WithCancel(context.Background())
    cancel()

    if _, err := service.ReceiveSpecimen(ctx, ReceiveInput{CatalogCode: "PC-CANCEL-01", Locality: "North Ridge", Material: "shale"}); err == nil {
        t.Fatal("ReceiveSpecimen succeeded after cancellation")
    }
    items, err := service.ListSpecimens(context.Background(), "")
    if err != nil {
        t.Fatal(err)
    }
    if len(items) != 0 {
        t.Fatalf("cancelled receive persisted %d specimen(s)", len(items))
    }
}

func TestRegressionCancelledPlanCreationDoesNotPersistPlanOrState(t *testing.T) {
    service := newService()
    specimen, err := service.ReceiveSpecimen(context.Background(), ReceiveInput{CatalogCode: "PC-CANCEL-02", Locality: "South Shelf", Material: "amber"})
    if err != nil {
        t.Fatal(err)
    }
    ctx, cancel := context.WithCancel(context.Background())
    cancel()

    if _, err := service.CreatePlan(ctx, specimen.ID, PlanInput{Technique: "micro-cleaning", RiskLevel: domain.RiskHigh}); err == nil {
        t.Fatal("CreatePlan succeeded after cancellation")
    }
    summary, err := service.GetSummary(context.Background(), specimen.ID)
    if err != nil {
        t.Fatal(err)
    }
    if summary.Plan != nil || summary.Specimen.State != domain.SpecimenReceived {
        t.Fatalf("cancelled plan creation changed summary: %#v", summary)
    }
}
