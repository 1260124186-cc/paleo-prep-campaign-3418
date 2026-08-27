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

func testServer() *Server {
	service := app.New(store.New(), ids.NewGenerator(), clock.Fixed{Value: time.Date(2026, 8, 24, 10, 0, 0, 0, time.UTC)}, notify.NewDispatcher(), metrics.New())
	return New(service)
}

func request(t *testing.T, handler http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	result := httptest.NewRecorder()
	handler.ServeHTTP(result, req)
	return result
}

func TestHTTPWorkflowCreatesSpecimenAndPlan(t *testing.T) {
	server := testServer()
	created := request(t, server.Handler(), http.MethodPost, "/api/specimens", `{"catalog_code":"PC-201","locality":"East Spur","material":"shale"}`)
	if created.Code != http.StatusCreated {
		t.Fatalf("create status = %d body=%s", created.Code, created.Body.String())
	}
	var specimen struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(created.Body.Bytes(), &specimen); err != nil {
		t.Fatal(err)
	}
	plan := request(t, server.Handler(), http.MethodPost, "/api/specimens/"+specimen.ID+"/plans", `{"technique":"micro-cleaning","risk_level":"medium"}`)
	if plan.Code != http.StatusCreated {
		t.Fatalf("plan status = %d body=%s", plan.Code, plan.Body.String())
	}
	summary := request(t, server.Handler(), http.MethodGet, "/api/specimens/"+specimen.ID+"/summary", "")
	if summary.Code != http.StatusOK || !bytes.Contains(summary.Body.Bytes(), []byte(`"preparing"`)) {
		t.Fatalf("summary status/body = %d %s", summary.Code, summary.Body.String())
	}
}

func TestHTTPRejectsUnknownMaterial(t *testing.T) {
	server := testServer()
	result := request(t, server.Handler(), http.MethodPost, "/api/specimens", `{"catalog_code":"PC-202","locality":"East Spur","material":"clay"}`)
	if result.Code != http.StatusCreated {
		t.Fatalf("initial receive = %d", result.Code)
	}
	var specimen struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(result.Body.Bytes(), &specimen)
	plan := request(t, server.Handler(), http.MethodPost, "/api/specimens/"+specimen.ID+"/plans", `{"technique":"micro-cleaning","risk_level":"medium"}`)
	if plan.Code != http.StatusBadRequest {
		t.Fatalf("plan status = %d body=%s", plan.Code, plan.Body.String())
	}
}
