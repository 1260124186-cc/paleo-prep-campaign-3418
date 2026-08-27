package app

import (
	"context"
	"example.com/paleo-prep-campaign/internal/domain"
	"testing"
)

func TestRegressionCompletedPlanHasNoActiveWindowButStillRenders(t *testing.T) {
	service := newService()
	specimen, err := service.ReceiveSpecimen(context.Background(), ReceiveInput{CatalogCode: "PC-801", Locality: "Granite Spur", Material: "shale"})
	if err != nil {
		t.Fatal(err)
	}
	plan, err := service.CreatePlan(context.Background(), specimen.ID, PlanInput{Technique: "micro-cleaning", RiskLevel: domain.RiskMedium})
	if err != nil {
		t.Fatal(err)
	}
	for _, input := range []ObservationInput{{Stage: domain.StageCleaning, Note: "matrix remains stable during gentle cleaning", Observer: "Li"}, {Stage: domain.StageImaging, Note: "imaging evidence confirms edge continuity", Observer: "Li"}, {Stage: domain.StageStabilizing, Note: "stability support remains secure across the specimen", Observer: "Li"}} {
		if _, err := service.AddObservation(context.Background(), plan.ID, input); err != nil {
			t.Fatal(err)
		}
	}
	defer func() {
		if recovered := recover(); recovered != nil {
			t.Fatalf("completed phase view panicked: %v", recovered)
		}
	}()
	view, err := service.PhaseWindows(context.Background(), specimen.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !view.Complete || view.Active != nil {
		t.Fatalf("completed view=%#v", view)
	}
}
