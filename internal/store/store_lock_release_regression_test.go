package store

import (
	"testing"
	"time"

	"example.com/paleo-prep-campaign/internal/domain"
)

func TestRegressionRejectedStoreMutationsReleaseLocks(t *testing.T) {
	now := time.Date(2026, 8, 24, 10, 0, 0, 0, time.UTC)
	mustSpecimen := func(t *testing.T, id, code, material string) domain.Specimen {
		t.Helper()
		item, err := domain.NewSpecimen(id, code, "North Ridge", material, now)
		if err != nil {
			t.Fatal(err)
		}
		return item
	}
	mustPlan := func(t *testing.T, id, specimenID, technique string) domain.Plan {
		t.Helper()
		item, err := domain.NewPlan(id, specimenID, technique, domain.RiskLow, now)
		if err != nil {
			t.Fatal(err)
		}
		return item
	}
	assertWriteReturns := func(t *testing.T, label string, write func() error) {
		t.Helper()
		done := make(chan error, 1)
		go func() { done <- write() }()
		select {
		case err := <-done:
			if err != nil {
				t.Fatalf("%s: %v", label, err)
			}
		case <-time.After(250 * time.Millisecond):
			t.Fatalf("%s blocked after a rejected store mutation", label)
		}
	}
	t.Run("duplicate plan", func(t *testing.T) {
		repo := New()
		first := mustSpecimen(t, "sp-first", "LOCK-301", "bone")
		second := mustSpecimen(t, "sp-second", "LOCK-302", "shale")
		if err := repo.CreateSpecimen(first); err != nil {
			t.Fatal(err)
		}
		if err := repo.CreateSpecimen(second); err != nil {
			t.Fatal(err)
		}
		if err := repo.CreatePlan(mustPlan(t, "pl-first", first.ID, "dry-brushing")); err != nil {
			t.Fatal(err)
		}
		if err := repo.CreatePlan(mustPlan(t, "pl-duplicate", first.ID, "dry-brushing")); err == nil {
			t.Fatal("duplicate active plan unexpectedly succeeded")
		}
		assertWriteReturns(t, "independent plan creation", func() error { return repo.CreatePlan(mustPlan(t, "pl-second", second.ID, "micro-cleaning")) })
	})
	t.Run("orphan observation", func(t *testing.T) {
		repo := New()
		if err := repo.AppendObservation(domain.Observation{ID: "ob-missing", PlanID: "missing", Stage: domain.StageCleaning, Note: "stable cleaning evidence", Observer: "Li", CreatedAt: now}); err == nil {
			t.Fatal("orphan observation unexpectedly succeeded")
		}
		assertWriteReturns(t, "specimen creation", func() error { return repo.CreateSpecimen(mustSpecimen(t, "sp-observation", "LOCK-303", "bone")) })
	})
	t.Run("orphan review", func(t *testing.T) {
		repo := New()
		if err := repo.AppendReview(domain.Review{ID: "rv-missing", PlanID: "missing", Reviewer: "Xu", Decision: domain.ReviewApproved, Comment: "Evidence is complete.", CreatedAt: now}); err == nil {
			t.Fatal("orphan review unexpectedly succeeded")
		}
		assertWriteReturns(t, "specimen creation", func() error { return repo.CreateSpecimen(mustSpecimen(t, "sp-review", "LOCK-304", "shale")) })
	})
}
