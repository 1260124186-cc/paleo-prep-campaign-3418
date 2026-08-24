package api

import (
	"example.com/paleo-prep-campaign/internal/app"
	"net/http"
)

func (s *Server) createSpecimen(w http.ResponseWriter, r *http.Request) {
	var input app.ReceiveInput
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	item, err := s.service.ReceiveSpecimen(operationContext(r), input)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}
func (s *Server) specimenSummary(w http.ResponseWriter, r *http.Request) {
	summary, err := s.service.GetSummary(r.Context(), r.PathValue("id"))
	if err != nil {
		writeDomainError(w, err)
	} else {
		writeJSON(w, http.StatusOK, map[string]any{"summary": summary, "observation_count": summary.ObservationCount})
	}
}
