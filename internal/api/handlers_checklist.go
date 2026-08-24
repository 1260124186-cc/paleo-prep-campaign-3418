package api

import "net/http"

func (s *Server) checklist(w http.ResponseWriter, r *http.Request) {
	checklist, err := s.service.ConservationChecklist(r.Context(), r.PathValue("id"))
	if err == nil {
		w.Header().Set("X-Checklist-Overall", string(checklist.Overall))
		writeJSON(w, http.StatusOK, checklist)
		return
	}
	writeDomainError(w, err)
}
