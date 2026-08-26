package httpapi

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"benzhi-project-4c5824ba-a25b-4437-9a4b-45ff6c77fb23/internal/application"
	"benzhi-project-4c5824ba-a25b-4437-9a4b-45ff6c77fb23/internal/domain"
)

func (h *Handler) ArchiveDrill(w http.ResponseWriter, r *http.Request) {
	var command application.ArchiveCommand
	if !decodeJSON(w, r, &command) {
		return
	}
	view, err := h.service.Archive(r.Context(), r.PathValue("id"), command)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, view)
}

func (h *Handler) GetAudit(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	from, _ := time.Parse(time.RFC3339, r.URL.Query().Get("from"))
	to, _ := time.Parse(time.RFC3339, r.URL.Query().Get("to"))
	eventType := r.URL.Query().Get("event_type")
	if eventType == "" {
		eventType = r.URL.Query().Get("type")
	}
	events, next, err := h.service.AuditTimelineFiltered(r.Context(), r.PathValue("id"), eventType, r.URL.Query().Get("actor"), from, to, r.URL.Query().Get("cursor"), limit)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": events, "next_cursor": next})
}

func (h *Handler) GetArchive(w http.ResponseWriter, r *http.Request) {
	summary, err := h.service.ArchiveSummary(r.Context(), r.PathValue("id"))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, summary)
}

func (h *Handler) DownloadArchive(w http.ResponseWriter, r *http.Request) {
	summary, err := h.service.ArchivePackage(r.Context(), r.PathValue("id"))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	if !summary.VerifyHash() {
		writeDomainError(w, &domain.RuleError{Code: "integrity_error", Message: "封存内容完整性校验失败"})
		return
	}
	raw, _ := json.Marshal(summary)
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Disposition", "attachment; filename=archive-"+r.PathValue("id")+".json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(raw)
}
