package api

import "net/http"

func (s *Server) dashboard(w http.ResponseWriter, r *http.Request) {
	value, err := s.service.GetDashboard(r.Context())
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, value)
}
