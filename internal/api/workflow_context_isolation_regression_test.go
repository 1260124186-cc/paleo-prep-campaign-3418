package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"
)

func TestRegressionObservationUsesItsPlanSpecimenAfterAnotherPlanStarts(t *testing.T) {
	server := testServer()
	create := func(code, locality, material string) string {
		response := request(t, server.Handler(), http.MethodPost, "/api/specimens", `{"catalog_code":"`+code+`","locality":"`+locality+`","material":"`+material+`"}`)
		if response.Code != http.StatusCreated {
			t.Fatalf("receive %s: status=%d body=%s", code, response.Code, response.Body.String())
		}
		var specimen struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(response.Body.Bytes(), &specimen); err != nil {
			t.Fatal(err)
		}
		return specimen.ID
	}
	boneID := create("BN-410", "North Ridge", "bone")
	amberID := create("AM-410", "Resin Ridge", "amber")
	bonePlan := request(t, server.Handler(), http.MethodPost, "/api/specimens/"+boneID+"/plans", `{"technique":"dry-brushing","risk_level":"low"}`)
	if bonePlan.Code != http.StatusCreated {
		t.Fatalf("bone plan: status=%d body=%s", bonePlan.Code, bonePlan.Body.String())
	}
	amberPlan := request(t, server.Handler(), http.MethodPost, "/api/specimens/"+amberID+"/plans", `{"technique":"micro-cleaning","risk_level":"low"}`)
	if amberPlan.Code != http.StatusCreated {
		t.Fatalf("amber plan: status=%d body=%s", amberPlan.Code, amberPlan.Body.String())
	}
	var plan struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(bonePlan.Body.Bytes(), &plan); err != nil {
		t.Fatal(err)
	}
	observation := request(t, server.Handler(), http.MethodPost, "/api/plans/"+plan.ID+"/observations", `{"stage":"cleaning","note":"dust removed","observer":"Li"}`)
	if observation.Code != http.StatusCreated {
		t.Fatalf("bone observation: status=%d body=%s", observation.Code, observation.Body.String())
	}
}

func TestRegressionReviewKeepsStateWithReviewedPlansSpecimen(t *testing.T) {
	server := testServer()
	create := func(code, locality, material string) string {
		response := request(t, server.Handler(), http.MethodPost, "/api/specimens", `{"catalog_code":"`+code+`","locality":"`+locality+`","material":"`+material+`"}`)
		if response.Code != http.StatusCreated {
			t.Fatalf("receive %s: status=%d body=%s", code, response.Code, response.Body.String())
		}
		var specimen struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(response.Body.Bytes(), &specimen); err != nil {
			t.Fatal(err)
		}
		return specimen.ID
	}
	createPlan := func(specimenID, technique string) string {
		response := request(t, server.Handler(), http.MethodPost, "/api/specimens/"+specimenID+"/plans", `{"technique":"`+technique+`","risk_level":"low"}`)
		if response.Code != http.StatusCreated {
			t.Fatalf("create plan: status=%d body=%s", response.Code, response.Body.String())
		}
		var plan struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(response.Body.Bytes(), &plan); err != nil {
			t.Fatal(err)
		}
		return plan.ID
	}
	boneID := create("BN-411", "North Ridge", "bone")
	amberID := create("AM-411", "Resin Ridge", "amber")
	bonePlanID := createPlan(boneID, "dry-brushing")
	_ = createPlan(amberID, "micro-cleaning")
	for _, body := range []string{
		`{"stage":"cleaning","note":"dry cleaning completed","observer":"Li"}`,
		`{"stage":"stabilizing","note":"stability verified for prepared surface","observer":"Li"}`,
	} {
		response := request(t, server.Handler(), http.MethodPost, "/api/plans/"+bonePlanID+"/observations", body)
		if response.Code != http.StatusCreated {
			t.Fatalf("add observation: status=%d body=%s", response.Code, response.Body.String())
		}
	}
	if response := request(t, server.Handler(), http.MethodPost, "/api/plans/"+bonePlanID+"/submit", ""); response.Code != http.StatusAccepted {
		t.Fatalf("submit: status=%d body=%s", response.Code, response.Body.String())
	}
	if response := request(t, server.Handler(), http.MethodPost, "/api/plans/"+bonePlanID+"/reviews", `{"reviewer":"Xu","decision":"approved","comment":"Evidence is complete."}`); response.Code != http.StatusOK {
		t.Fatalf("review: status=%d body=%s", response.Code, response.Body.String())
	}
	bone := request(t, server.Handler(), http.MethodGet, "/api/specimens/"+boneID+"/summary", "")
	amber := request(t, server.Handler(), http.MethodGet, "/api/specimens/"+amberID+"/summary", "")
	if bone.Code != http.StatusOK || !bytes.Contains(bone.Body.Bytes(), []byte(`"state":"preserved"`)) || !bytes.Contains(bone.Body.Bytes(), []byte(`"state":"completed"`)) {
		t.Fatalf("bone summary: status=%d body=%s", bone.Code, bone.Body.String())
	}
	if amber.Code != http.StatusOK || !bytes.Contains(amber.Body.Bytes(), []byte(`"state":"preparing"`)) {
		t.Fatalf("amber summary: status=%d body=%s", amber.Code, amber.Body.String())
	}
}
