package httpapi

import (
	"net/http"

	"benzhi-project-4c5824ba-a25b-4437-9a4b-45ff6c77fb23/internal/web"
)

func (h *Handler) WorkbenchPage(w http.ResponseWriter, r *http.Request) {
	data, err := web.IndexHTML()
	if err != nil {
		writeError(w, 500, "asset_error", "页面资源不可用")
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(data)
}

func (h *Handler) Stylesheet(w http.ResponseWriter, r *http.Request) {
	data, err := web.CSS()
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/css; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	_, _ = w.Write(data)
}

func (h *Handler) JavaScript(w http.ResponseWriter, r *http.Request) {
	data, err := web.JavaScript()
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	_, _ = w.Write(data)
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
