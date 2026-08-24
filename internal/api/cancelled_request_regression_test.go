package api

import (
    "bytes"
    "context"
    "net/http"
    "net/http/httptest"
    "testing"
)

func TestRegressionCancelledCreateRequestDoesNotCreateSpecimen(t *testing.T) {
    server := testServer()
    ctx, cancel := context.WithCancel(context.Background())
    cancel()
    req := httptest.NewRequest(http.MethodPost, "/api/specimens", bytes.NewBufferString(`{"catalog_code":"PC-CANCEL-03","locality":"East Spur","material":"shale"}`)).WithContext(ctx)
    req.Header.Set("Content-Type", "application/json")
    result := httptest.NewRecorder()
    server.Handler().ServeHTTP(result, req)

    if result.Code < http.StatusBadRequest {
        t.Fatalf("cancelled request returned success status %d: %s", result.Code, result.Body.String())
    }
    listed := request(t, server.Handler(), http.MethodGet, "/api/specimens", "")
    if bytes.Contains(listed.Body.Bytes(), []byte("PC-CANCEL-03")) {
        t.Fatalf("cancelled HTTP request still created a specimen: %s", listed.Body.String())
    }
}
