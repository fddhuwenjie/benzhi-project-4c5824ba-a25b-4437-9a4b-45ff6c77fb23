package httpapi

import (
	"net/http"

	"benzhi-project-4c5824ba-a25b-4437-9a4b-45ff6c77fb23/internal/application"
)

func (h *Handler) ListDrills(w http.ResponseWriter, r *http.Request) {
	views, err := h.service.ListCases(r.Context())
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": views})
}

func (h *Handler) CreateDrill(w http.ResponseWriter, r *http.Request) {
	var command application.CreateCaseCommand
	if !decodeJSON(w, r, &command) {
		return
	}
	view, err := h.service.CreateCase(r.Context(), command)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, view)
}

func (h *Handler) GetDrill(w http.ResponseWriter, r *http.Request) {
	view, err := h.service.GetCase(r.Context(), r.PathValue("id"))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, view)
}

func (h *Handler) RecordPreflight(w http.ResponseWriter, r *http.Request) {
	var command application.RecordPreflightCommand
	if !decodeJSON(w, r, &command) {
		return
	}
	view, err := h.service.RecordPreflight(r.Context(), r.PathValue("id"), command)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, view)
}

func (h *Handler) RecordPreflightBatch(w http.ResponseWriter, r *http.Request) {
	var command application.BatchPreflightCommand
	if !decodeJSON(w, r, &command) {
		return
	}
	view, err := h.service.RecordPreflightBatch(r.Context(), r.PathValue("id"), command)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, view)
}
func (h *Handler) ReviseDrill(w http.ResponseWriter, r *http.Request) {
	var command application.ReviseCaseCommand
	if !decodeJSON(w, r, &command) {
		return
	}
	view, err := h.service.ReviseCase(r.Context(), r.PathValue("id"), command)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, view)
}
func (h *Handler) PauseDrill(w http.ResponseWriter, r *http.Request) {
	var command application.PauseCommand
	if !decodeJSON(w, r, &command) {
		return
	}
	view, err := h.service.Pause(r.Context(), r.PathValue("id"), command)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, view)
}
func (h *Handler) ResumeDrill(w http.ResponseWriter, r *http.Request) {
	var command application.ResumeCommand
	if !decodeJSON(w, r, &command) {
		return
	}
	view, err := h.service.Resume(r.Context(), r.PathValue("id"), command)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, view)
}

func (h *Handler) SubmitExecution(w http.ResponseWriter, r *http.Request) {
	var command application.SubmitExecutionCommand
	if !decodeJSON(w, r, &command) {
		return
	}
	view, err := h.service.SubmitExecution(r.Context(), r.PathValue("id"), command)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, view)
}

func (h *Handler) RecordCheckpoint(w http.ResponseWriter, r *http.Request) {
	var command application.RecordCheckpointCommand
	if !decodeJSON(w, r, &command) {
		return
	}
	view, err := h.service.RecordCheckpoint(r.Context(), r.PathValue("id"), command)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, view)
}

func (h *Handler) CorrectCheckpoint(w http.ResponseWriter, r *http.Request) {
	var command application.CorrectCheckpointCommand
	if !decodeJSON(w, r, &command) {
		return
	}
	view, err := h.service.CorrectCheckpoint(r.Context(), r.PathValue("id"), r.PathValue("checkpointID"), command)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, view)
}
