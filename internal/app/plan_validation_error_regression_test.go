package app

import (
    "context"
    "errors"
    "testing"
    "time"

    "example.com/paleo-prep-campaign/internal/clock"
    "example.com/paleo-prep-campaign/internal/domain"
    "example.com/paleo-prep-campaign/internal/ids"
    "example.com/paleo-prep-campaign/internal/metrics"
    "example.com/paleo-prep-campaign/internal/notify"
    "example.com/paleo-prep-campaign/internal/store"
)

func TestRegressionCreatePlanReturnsRecognizableTechniqueValidationError(t *testing.T) {
    service := New(store.New(), ids.NewGenerator(), clock.Fixed{Value: time.Date(2026, 8, 24, 10, 0, 0, 0, time.UTC)}, notify.NewDispatcher(), metrics.New())
    specimen, err := service.ReceiveSpecimen(context.Background(), ReceiveInput{CatalogCode: "AM-712", Locality: "Resin Ridge", Material: "amber"})
    if err != nil { t.Fatal(err) }
    _, err = service.CreatePlan(context.Background(), specimen.ID, PlanInput{Technique: "dry-brushing", RiskLevel: domain.RiskMedium})
    if !errors.Is(err, domain.ErrInvalid) { t.Fatalf("expected recognizable validation error, got %v", err) }
}
