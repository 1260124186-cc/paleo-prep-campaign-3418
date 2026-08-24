package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func requestWithTimeout(handler http.Handler, method, path, body string, timeout time.Duration) <-chan *httptest.ResponseRecorder {
	done := make(chan *httptest.ResponseRecorder, 1)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()
		req := httptest.NewRequest(method, path, bodyReader(body)).WithContext(ctx)
		req.Header.Set("Content-Type", "application/json")
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, req)
		done <- recorder
	}()
	return done
}

func bodyReader(body string) *strings.Reader { return strings.NewReader(body) }

func waitForResponse(t *testing.T, done <-chan *httptest.ResponseRecorder, label string) *httptest.ResponseRecorder {
	t.Helper()
	select {
	case response := <-done:
		return response
	case <-time.After(250 * time.Millisecond):
		t.Fatalf("%s did not return after a rejected request; a store lock appears to remain held", label)
		return nil
	}
}

func TestRegressionRejectedHTTPRequestsReleaseStoreLocks(t *testing.T) {
	cases := []struct {
		name           string
		prepare        func(*Server)
		rejectedMethod string
		rejectedPath   string
		rejectedBody   string
	}{
		{name: "missing specimen summary", rejectedMethod: http.MethodGet, rejectedPath: "/api/specimens/missing/summary"},
		{name: "missing plan observation", rejectedMethod: http.MethodPost, rejectedPath: "/api/plans/missing/observations", rejectedBody: `{"stage":"cleaning","note":"stable cleaning observation","observer":"Li"}`},
		{name: "duplicate specimen intake", prepare: func(server *Server) {
			response := request(t, server.Handler(), http.MethodPost, "/api/specimens", `{"catalog_code":"LOCK-100","locality":"North Ridge","material":"bone"}`)
			if response.Code != http.StatusCreated {
				t.Fatalf("setup intake = %d: %s", response.Code, response.Body.String())
			}
		}, rejectedMethod: http.MethodPost, rejectedPath: "/api/specimens", rejectedBody: `{"catalog_code":"LOCK-100","locality":"North Ridge","material":"bone"}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			server := testServer()
			if tc.prepare != nil {
				tc.prepare(server)
			}
			rejected := request(t, server.Handler(), tc.rejectedMethod, tc.rejectedPath, tc.rejectedBody)
			if rejected.Code < http.StatusBadRequest {
				t.Fatalf("rejected status = %d body=%s", rejected.Code, rejected.Body.String())
			}
			recovered := waitForResponse(t, requestWithTimeout(server.Handler(), http.MethodPost, "/api/specimens", `{"catalog_code":"LOCK-200","locality":"South Shelf","material":"shale"}`, 100*time.Millisecond), tc.name)
			if recovered.Code != http.StatusCreated {
				t.Fatalf("follow-up intake = %d body=%s", recovered.Code, recovered.Body.String())
			}
		})
	}
}
