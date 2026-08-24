package api

import (
    "encoding/json"
    "net/http"
    "testing"
)

func TestRegressionCreatePlanPreservesTechniqueValidationError(t *testing.T) {
    server := testServer()
    received := request(t, server.Handler(), http.MethodPost, "/api/specimens", `{"catalog_code":"AM-711","locality":"Resin Ridge","material":"amber"}`)
    if received.Code != http.StatusCreated { t.Fatalf("receive status=%d body=%s", received.Code, received.Body.String()) }
    var specimen struct{ ID string `json:"id"` }
    if err := json.Unmarshal(received.Body.Bytes(), &specimen); err != nil { t.Fatal(err) }
    created := request(t, server.Handler(), http.MethodPost, "/api/specimens/"+specimen.ID+"/plans", `{"technique":"dry-brushing","risk_level":"medium"}`)
    if created.Code != http.StatusBadRequest { t.Fatalf("plan status=%d body=%s", created.Code, created.Body.String()) }
}
