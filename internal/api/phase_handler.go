package api

import "net/http"

func (s *Server) phaseWindows(w http.ResponseWriter, r *http.Request) {
	view, err := s.service.PhaseWindows(r.Context(), r.PathValue("id"))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	if view.Windows.NextStage == "" {
		w.Header().Set("X-Next-Stage", "complete")
	} else {
		w.Header().Set("X-Next-Stage", string(view.Windows.NextStage))
	}
	writeJSON(w, http.StatusOK, view)
}
