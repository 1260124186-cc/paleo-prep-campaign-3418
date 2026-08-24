package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"example.com/paleo-prep-campaign/internal/app"
	"example.com/paleo-prep-campaign/internal/clock"
	"example.com/paleo-prep-campaign/internal/ids"
	"example.com/paleo-prep-campaign/internal/metrics"
	"example.com/paleo-prep-campaign/internal/notify"
	"example.com/paleo-prep-campaign/internal/store"
)

func checklistRegressionServer() *Server {
	service := app.New(store.New(), ids.NewGenerator(), clock.Fixed{Value: time.Date(2026, 8, 24, 10, 0, 0, 0, time.UTC)}, notify.NewDispatcher(), metrics.New())
	return New(service)
}
func checklistRequest(handler http.Handler, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	result := httptest.NewRecorder()
	handler.ServeHTTP(result, req)
	return result
}
func requireChecklistStatus(t *testing.T, result *httptest.ResponseRecorder, want string) {
	t.Helper()
	if result.Code != http.StatusOK {
		t.Fatalf("checklist status = %d body=%s", result.Code, result.Body.String())
	}
	var value struct {
		Overall string `json:"overall"`
	}
	if err := json.Unmarshal(result.Body.Bytes(), &value); err != nil {
		t.Fatal(err)
	}
	if value.Overall != want {
		t.Fatalf("checklist overall = %q, want %q body=%s", value.Overall, want, result.Body.String())
	}
}
func requireReadiness(t *testing.T, result *httptest.ResponseRecorder, want bool) {
	t.Helper()
	if result.Code != http.StatusOK {
		t.Fatalf("readiness status = %d body=%s", result.Code, result.Body.String())
	}
	var value struct {
		Ready bool `json:"ready"`
	}
	if err := json.Unmarshal(result.Body.Bytes(), &value); err != nil {
		t.Fatal(err)
	}
	if value.Ready != want {
		t.Fatalf("readiness ready = %t, want %t body=%s", value.Ready, want, result.Body.String())
	}
}

func TestRegressionChecklistRefreshesAfterObservationLifecycle(t *testing.T) {
	server := checklistRegressionServer()
	created := checklistRequest(server.Handler(), http.MethodPost, "/api/specimens", `{"catalog_code":"PC-CACHE-01","locality":"North Shelf","material":"limestone"}`)
	if created.Code != http.StatusCreated {
		t.Fatalf("receive specimen = %d body=%s", created.Code, created.Body.String())
	}
	var specimen struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(created.Body.Bytes(), &specimen); err != nil {
		t.Fatal(err)
	}
	planCreated := checklistRequest(server.Handler(), http.MethodPost, "/api/specimens/"+specimen.ID+"/plans", `{"technique":"micro-cleaning","risk_level":"medium"}`)
	if planCreated.Code != http.StatusCreated {
		t.Fatalf("create plan = %d body=%s", planCreated.Code, planCreated.Body.String())
	}
	var plan struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(planCreated.Body.Bytes(), &plan); err != nil {
		t.Fatal(err)
	}
	initial := checklistRequest(server.Handler(), http.MethodGet, "/api/specimens/"+specimen.ID+"/checklist", "")
	requireChecklistStatus(t, initial, "blocked")
	initialReadiness := checklistRequest(server.Handler(), http.MethodGet, "/api/plans/"+plan.ID+"/readiness", "")
	requireReadiness(t, initialReadiness, false)
	for _, body := range []string{`{"stage":"cleaning","note":"matrix remains stable during gentle cleaning","observer":"Li"}`, `{"stage":"imaging","note":"imaging evidence confirms edge continuity","observer":"Li"}`} {
		observation := checklistRequest(server.Handler(), http.MethodPost, "/api/plans/"+plan.ID+"/observations", body)
		if observation.Code != http.StatusCreated {
			t.Fatalf("add observation = %d body=%s", observation.Code, observation.Body.String())
		}
	}
	refreshed := checklistRequest(server.Handler(), http.MethodGet, "/api/specimens/"+specimen.ID+"/checklist", "")
	requireChecklistStatus(t, refreshed, "waiting")
	refreshedReadiness := checklistRequest(server.Handler(), http.MethodGet, "/api/plans/"+plan.ID+"/readiness", "")
	requireReadiness(t, refreshedReadiness, true)
}
