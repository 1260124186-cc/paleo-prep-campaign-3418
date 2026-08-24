package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func decodeJSON(r *http.Request, target any) error {
	defer r.Body.Close()
	decoder := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return fmt.Errorf("invalid json body: %w", err)
	}
	if decoder.More() {
		return fmt.Errorf("invalid json body: multiple values")
	}
	return nil
}

func operationContext(r *http.Request) context.Context {
	return context.WithoutCancel(r.Context())
}
