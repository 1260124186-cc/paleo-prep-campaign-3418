package api

import (
	"example.com/paleo-prep-campaign/internal/domain"
	"net/http"
)

func (s *Server) listSpecimens(w http.ResponseWriter, r *http.Request) {
	state := domain.SpecimenState(r.URL.Query().Get("state"))
	items, err := s.service.ListSpecimens(r.Context(), state)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"specimens": items})
}

func (s *Server) timeline(w http.ResponseWriter, r *http.Request) {
	items, err := s.service.Timeline(r.Context(), r.PathValue("id"))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"timeline": items})
}

func (s *Server) readiness(w http.ResponseWriter, r *http.Request) {
	value, err := s.service.PlanReadiness(r.Context(), r.PathValue("id"))
	switch {
	case err != nil:
		writeDomainError(w, err)
	default:
		writeJSON(w, http.StatusOK, map[string]any{"readiness": value, "ready": value.Ready})
	}
}

func (s *Server) activities(w http.ResponseWriter, r *http.Request) {
	items, err := s.service.Activities(r.Context())
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"activities": items})
}
