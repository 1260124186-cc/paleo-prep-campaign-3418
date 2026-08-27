package api

import (
	"encoding/json"
	"net/http"
	"testing"
)

func specimenForBoundary(t *testing.T, server *Server, code string) string {
	t.Helper()
	r := request(t, server.Handler(), http.MethodPost, "/api/specimens", `{"catalog_code":"`+code+`","locality":"East Spur","material":"shale"}`)
	if r.Code != http.StatusCreated {
		t.Fatalf("create specimen=%d %s", r.Code, r.Body.String())
	}
	var x struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(r.Body.Bytes(), &x); err != nil {
		t.Fatal(err)
	}
	return x.ID
}
func planForBoundary(t *testing.T, server *Server, id string) string {
	t.Helper()
	r := request(t, server.Handler(), http.MethodPost, "/api/specimens/"+id+"/plans", `{"technique":"micro-cleaning","risk_level":"medium"}`)
	if r.Code != http.StatusCreated {
		t.Fatalf("create plan=%d %s", r.Code, r.Body.String())
	}
	var x struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(r.Body.Bytes(), &x); err != nil {
		t.Fatal(err)
	}
	return x.ID
}
func TestRegressionBusinessValidationKeepsClientErrorBoundary(t *testing.T) {
	server := testServer()
	specimenID := specimenForBoundary(t, server, "PC-713")
	invalidPlan := request(t, server.Handler(), http.MethodPost, "/api/specimens/"+specimenID+"/plans", `{"technique":"water-rinse","risk_level":"medium"}`)
	if invalidPlan.Code != http.StatusBadRequest {
		t.Fatalf("invalid plan status=%d body=%s", invalidPlan.Code, invalidPlan.Body.String())
	}
	planID := planForBoundary(t, server, specimenID)
	invalidObservation := request(t, server.Handler(), http.MethodPost, "/api/plans/"+planID+"/observations", `{"stage":"imaging","note":"short note","observer":"Li"}`)
	if invalidObservation.Code != http.StatusBadRequest {
		t.Fatalf("invalid observation status=%d body=%s", invalidObservation.Code, invalidObservation.Body.String())
	}
	invalidSubmission := request(t, server.Handler(), http.MethodPost, "/api/plans/"+planID+"/submit", "")
	if invalidSubmission.Code != http.StatusBadRequest {
		t.Fatalf("invalid submit status=%d body=%s", invalidSubmission.Code, invalidSubmission.Body.String())
	}
	invalidReview := request(t, server.Handler(), http.MethodPost, "/api/plans/"+planID+"/reviews", `{"reviewer":"Xu","decision":"approved","comment":"Evidence is complete."}`)
	if invalidReview.Code != http.StatusBadRequest {
		t.Fatalf("invalid review status=%d body=%s", invalidReview.Code, invalidReview.Body.String())
	}
}
