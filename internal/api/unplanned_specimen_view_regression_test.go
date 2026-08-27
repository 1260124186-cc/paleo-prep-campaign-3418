package api

import (
	"encoding/json"
	"net/http"
	"testing"
)

func unplannedSpecimen(t *testing.T, s *Server) string {
	t.Helper()
	r := request(t, s.Handler(), http.MethodPost, "/api/specimens", `{"catalog_code":"PC-915","locality":"West Bluff","material":"amber"}`)
	if r.Code != http.StatusCreated {
		t.Fatalf("create=%d %s", r.Code, r.Body.String())
	}
	var x struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(r.Body.Bytes(), &x); err != nil {
		t.Fatal(err)
	}
	return x.ID
}
func TestRegressionUnplannedSpecimenViewsReturnDomainErrors(t *testing.T) {
	s := testServer()
	id := unplannedSpecimen(t, s)
	for path, want := range map[string]int{"/api/specimens/" + id + "/checklist": http.StatusNotFound, "/api/specimens/" + id + "/phase-windows": http.StatusNotFound, "/api/specimens/" + id + "/timeline": http.StatusOK, "/api/specimens/" + id + "/advisory": http.StatusNotFound} {
		r := request(t, s.Handler(), http.MethodGet, path, "")
		if r.Code != want {
			t.Fatalf("%s status=%d want=%d body=%s", path, r.Code, want, r.Body.String())
		}
	}
}
