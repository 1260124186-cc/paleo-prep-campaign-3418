package api

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestRegressionDashboardTracksCompletedPreparationLifecycle(t *testing.T) {
	server := testServer()
	specimen := request(t, server.Handler(), http.MethodPost, "/api/specimens", `{"catalog_code":"PC-817","locality":"North Ridge","material":"shale"}`)
	if specimen.Code != http.StatusCreated {
		t.Fatalf("create specimen=%d body=%s", specimen.Code, specimen.Body.String())
	}
	var created struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(specimen.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	plan := request(t, server.Handler(), http.MethodPost, "/api/specimens/"+created.ID+"/plans", `{"technique":"micro-cleaning","risk_level":"low"}`)
	if plan.Code != http.StatusCreated {
		t.Fatalf("create plan=%d body=%s", plan.Code, plan.Body.String())
	}
	var admitted struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(plan.Body.Bytes(), &admitted); err != nil {
		t.Fatal(err)
	}
	for _, body := range []string{
		`{"stage":"cleaning","note":"Matrix is stable after gentle cleaning.","observer":"Li"}`,
		`{"stage":"stabilizing","note":"Consolidant stability is confirmed across the exposed surface.","observer":"Li"}`,
	} {
		response := request(t, server.Handler(), http.MethodPost, "/api/plans/"+admitted.ID+"/observations", body)
		if response.Code != http.StatusCreated {
			t.Fatalf("add observation=%d body=%s", response.Code, response.Body.String())
		}
	}
	if response := request(t, server.Handler(), http.MethodPost, "/api/plans/"+admitted.ID+"/submit", ""); response.Code != http.StatusAccepted {
		t.Fatalf("submit=%d body=%s", response.Code, response.Body.String())
	}
	if response := request(t, server.Handler(), http.MethodPost, "/api/plans/"+admitted.ID+"/reviews", `{"reviewer":"Xu","decision":"approved","comment":"Evidence is complete and ready for preservation."}`); response.Code != http.StatusOK {
		t.Fatalf("review=%d body=%s", response.Code, response.Body.String())
	}
	dashboard := request(t, server.Handler(), http.MethodGet, "/api/dashboard", "")
	if dashboard.Code != http.StatusOK {
		t.Fatalf("dashboard=%d body=%s", dashboard.Code, dashboard.Body.String())
	}
	var view struct {
		Preserved int `json:"preserved"`
		Events    int `json:"events"`
	}
	if err := json.Unmarshal(dashboard.Body.Bytes(), &view); err != nil {
		t.Fatal(err)
	}
	if view.Preserved != 1 || view.Events != 6 {
		t.Fatalf("dashboard preserved/events=%d/%d, want 1/6; body=%s", view.Preserved, view.Events, dashboard.Body.String())
	}
}
