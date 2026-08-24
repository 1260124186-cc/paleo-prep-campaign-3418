package api

import (
	"example.com/paleo-prep-campaign/internal/app"
	"net/http"
)

type Server struct {
	service *app.Service
	mux     *http.ServeMux
}

func New(service *app.Service) *Server {
	server := &Server{service: service, mux: http.NewServeMux()}
	server.routes()
	return server
}
func (s *Server) Handler() http.Handler { return s.mux }
func (s *Server) routes() {
	s.mux.HandleFunc("GET /healthz", s.health)
	s.mux.HandleFunc("GET /api/dashboard", s.dashboard)
	s.mux.HandleFunc("POST /api/specimens", s.createSpecimen)
	s.mux.HandleFunc("GET /api/specimens", s.listSpecimens)
	s.mux.HandleFunc("GET /api/specimens/{id}/summary", s.specimenSummary)
	s.mux.HandleFunc("GET /api/specimens/{id}/timeline", s.timeline)
	s.mux.HandleFunc("GET /api/specimens/{id}/advisory", s.advisory)
	s.mux.HandleFunc("GET /api/specimens/{id}/checklist", s.checklist)
	s.mux.HandleFunc("GET /api/specimens/{id}/phase-windows", s.phaseWindows)
	s.mux.HandleFunc("POST /api/specimens/{id}/plans", s.createPlan)
	s.mux.HandleFunc("POST /api/plans/{id}/observations", s.addObservation)
	s.mux.HandleFunc("GET /api/plans/{id}/readiness", s.readiness)
	s.mux.HandleFunc("GET /api/activities", s.activities)
	s.mux.HandleFunc("POST /api/plans/{id}/submit", s.submitPlan)
	s.mux.HandleFunc("POST /api/plans/{id}/reviews", s.reviewPlan)
}
func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
