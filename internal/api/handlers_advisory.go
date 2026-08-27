package api

import "net/http"

func (s *Server) advisory(w http.ResponseWriter, r *http.Request) {
	value, err := s.service.PlanAdvisory(r.Context(), r.PathValue("id"))
	if err == nil {
		writeJSON(w, http.StatusOK, map[string]any{"advisory": value, "specimen_id": value.SpecimenID})
		return
	}
	writeDomainError(w, err)
}
