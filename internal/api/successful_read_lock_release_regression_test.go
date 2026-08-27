package api

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"
)

func createAfterRead(t *testing.T, s *Server, code string) {
	t.Helper()
	done := make(chan *httpResponse, 1)
	go func() {
		r := request(t, s.Handler(), http.MethodPost, "/api/specimens", `{"catalog_code":"`+code+`","locality":"North Ridge","material":"shale"}`)
		done <- &httpResponse{code: r.Code, body: r.Body.String()}
	}()
	select {
	case r := <-done:
		if r.code != http.StatusCreated {
			t.Fatalf("create=%d %s", r.code, r.body)
		}
	case <-time.After(300 * time.Millisecond):
		t.Fatalf("successful read left the store locked; later create did not return")
	}
}

type httpResponse struct {
	code int
	body string
}

func readFixture(t *testing.T, s *Server, code string) (string, string) {
	t.Helper()
	r := request(t, s.Handler(), http.MethodPost, "/api/specimens", `{"catalog_code":"`+code+`","locality":"North Ridge","material":"shale"}`)
	if r.Code != http.StatusCreated {
		t.Fatalf("seed=%d %s", r.Code, r.Body.String())
	}
	var x struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(r.Body.Bytes(), &x); err != nil {
		t.Fatal(err)
	}
	p := request(t, s.Handler(), http.MethodPost, "/api/specimens/"+x.ID+"/plans", `{"technique":"micro-cleaning","risk_level":"medium"}`)
	if p.Code != http.StatusCreated {
		t.Fatalf("plan=%d %s", p.Code, p.Body.String())
	}
	var y struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(p.Body.Bytes(), &y); err != nil {
		t.Fatal(err)
	}
	return x.ID, y.ID
}
func TestRegressionSuccessfulReadsReleaseStoreLocks(t *testing.T) {
	tests := []struct {
		name string
		read func(*testing.T, *Server)
	}{
		{"catalog", func(t *testing.T, s *Server) {
			r := request(t, s.Handler(), http.MethodGet, "/api/specimens", "")
			if r.Code != http.StatusOK {
				t.Fatal(r.Code)
			}
		}},
		{"dashboard", func(t *testing.T, s *Server) {
			r := request(t, s.Handler(), http.MethodGet, "/api/dashboard", "")
			if r.Code != http.StatusOK {
				t.Fatal(r.Code)
			}
		}},
		{"activities", func(t *testing.T, s *Server) {
			r := request(t, s.Handler(), http.MethodGet, "/api/activities", "")
			if r.Code != http.StatusOK {
				t.Fatal(r.Code)
			}
		}},
		{"summary", func(t *testing.T, s *Server) {
			id, _ := readFixture(t, s, "PC-964")
			r := request(t, s.Handler(), http.MethodGet, "/api/specimens/"+id+"/summary", "")
			if r.Code != http.StatusOK {
				t.Fatal(r.Code)
			}
		}},
	}
	for i, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := testServer()
			tt.read(t, s)
			createAfterRead(t, s, "PC-96"+string(rune('5'+i)))
		})
	}
}
