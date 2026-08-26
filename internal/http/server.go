package httpapi

import (
	"net/http"
	"time"

	"benzhi-project-4c5824ba-a25b-4437-9a4b-45ff6c77fb23/internal/application"
)

type Handler struct {
	service *application.Service
	mux     *http.ServeMux
}

func NewHandler(service *application.Service) *Handler {
	h := &Handler{service: service, mux: http.NewServeMux()}
	h.routes()
	return h
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("Referrer-Policy", "same-origin")
	w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self'; script-src 'self'; connect-src 'self'; base-uri 'none'; frame-ancestors 'none'")
	h.mux.ServeHTTP(w, r)
}

func (h *Handler) routes() {
	h.mux.HandleFunc("GET /", h.WorkbenchPage)
	h.mux.HandleFunc("GET /assets/app.css", h.Stylesheet)
	h.mux.HandleFunc("GET /assets/app.js", h.JavaScript)
	h.mux.HandleFunc("GET /healthz", h.Health)
	h.mux.HandleFunc("GET /api/drills", h.ListDrills)
	h.mux.HandleFunc("POST /api/drills", h.CreateDrill)
	h.mux.HandleFunc("GET /api/drills/{id}", h.GetDrill)
	h.mux.HandleFunc("POST /api/drills/{id}/preflight", h.RecordPreflight)
	h.mux.HandleFunc("POST /api/drills/{id}/preflight/batch", h.RecordPreflightBatch)
	h.mux.HandleFunc("POST /api/drills/{id}/revise", h.ReviseDrill)
	h.mux.HandleFunc("POST /api/drills/{id}/revision", h.ReviseDrill)
	h.mux.HandleFunc("POST /api/drills/{id}/submit", h.SubmitExecution)
	h.mux.HandleFunc("POST /api/drills/{id}/checkpoints", h.RecordCheckpoint)
	h.mux.HandleFunc("POST /api/drills/{id}/pause", h.PauseDrill)
	h.mux.HandleFunc("POST /api/drills/{id}/resume", h.ResumeDrill)
	h.mux.HandleFunc("POST /api/drills/{id}/checkpoints/{checkpointID}/correct", h.CorrectCheckpoint)
	h.mux.HandleFunc("POST /api/drills/{id}/deviations", h.RegisterDeviation)
	h.mux.HandleFunc("POST /api/drills/{id}/deviations/{deviationID}/contain", h.ContainDeviation)
	h.mux.HandleFunc("POST /api/drills/{id}/deviations/{deviationID}/plan", h.PlanRemediation)
	h.mux.HandleFunc("POST /api/drills/{id}/deviations/{deviationID}/review", h.ReviewRemediation)
	h.mux.HandleFunc("POST /api/drills/{id}/deviations/{deviationID}/reruns", h.RecordRerun)
	h.mux.HandleFunc("POST /api/drills/{id}/deviations/{deviationID}/extensions", h.RequestExtension)
	h.mux.HandleFunc("POST /api/drills/{id}/deviations/{deviationID}/extensions/decide", h.DecideExtension)
	h.mux.HandleFunc("POST /api/drills/{id}/archive", h.ArchiveDrill)
	h.mux.HandleFunc("GET /api/drills/{id}/audit", h.GetAudit)
	h.mux.HandleFunc("GET /api/drills/{id}/archive", h.GetArchive)
	h.mux.HandleFunc("GET /api/drills/{id}/archive/download", h.DownloadArchive)
}

func NewHTTPServer(addr string, handler http.Handler) *http.Server {
	return &http.Server{Addr: addr, Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second}
}
