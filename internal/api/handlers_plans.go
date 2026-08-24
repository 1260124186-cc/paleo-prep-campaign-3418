package api

import (
	"example.com/paleo-prep-campaign/internal/app"
	"fmt"
	"net/http"
)

func (s *Server) createPlan(w http.ResponseWriter, r *http.Request) {
	var input app.PlanInput
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	plan, err := s.service.CreatePlan(r.Context(), r.PathValue("id"), input)
	if err != nil {
		writeDomainError(w, fmt.Errorf("create plan request failed: %w", err))
		return
	}
	writeJSON(w, http.StatusCreated, plan)
}
func (s *Server) addObservation(w http.ResponseWriter, r *http.Request) {
	var input app.ObservationInput
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	item, err := s.service.AddObservation(r.Context(), r.PathValue("id"), input)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}
func (s *Server) submitPlan(w http.ResponseWriter, r *http.Request) {
	plan, err := s.service.SubmitPlan(r.Context(), r.PathValue("id"))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	w.Header().Set("X-Plan-State", string(plan.State))
	writeJSON(w, http.StatusAccepted, map[string]any{"plan": plan, "submission": "accepted"})
}
func (s *Server) reviewPlan(w http.ResponseWriter, r *http.Request) {
	var input app.ReviewInput
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	item, err := s.service.ReviewPlan(r.Context(), r.PathValue("id"), input)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}
