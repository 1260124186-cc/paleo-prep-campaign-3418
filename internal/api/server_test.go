package api

import (
	"bytes"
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
	service := app.New(store.New(), ids.NewGenerator(), clock.Fixed{Value: time.Date(2026, 8, 24, 14, 0, 0, 0, time.UTC)}, notify.NewDispatcher(), metrics.New())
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
