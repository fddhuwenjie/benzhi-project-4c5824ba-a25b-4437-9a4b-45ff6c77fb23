package httpapi

import (
	"net/http"

	"benzhi-project-4c5824ba-a25b-4437-9a4b-45ff6c77fb23/internal/application"
)

func (h *Handler) RegisterDeviation(w http.ResponseWriter, r *http.Request) {
	var command application.RegisterDeviationCommand
	if !decodeJSON(w, r, &command) {
		return
	}
	view, err := h.service.RegisterDeviation(r.Context(), r.PathValue("id"), command)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, view)
}

func (h *Handler) ContainDeviation(w http.ResponseWriter, r *http.Request) {
	var command application.ContainDeviationCommand
	if !decodeJSON(w, r, &command) {
		return
	}
	view, err := h.service.ContainDeviation(r.Context(), r.PathValue("id"), r.PathValue("deviationID"), command)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, view)
}

func (h *Handler) PlanRemediation(w http.ResponseWriter, r *http.Request) {
	var command application.PlanRemediationCommand
	if !decodeJSON(w, r, &command) {
		return
	}
	view, err := h.service.PlanRemediation(r.Context(), r.PathValue("id"), r.PathValue("deviationID"), command)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, view)
}

func (h *Handler) ReviewRemediation(w http.ResponseWriter, r *http.Request) {
	var command application.ReviewRemediationCommand
	if !decodeJSON(w, r, &command) {
		return
	}
	view, err := h.service.ReviewRemediation(r.Context(), r.PathValue("id"), r.PathValue("deviationID"), command)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, view)
}

func (h *Handler) RecordRerun(w http.ResponseWriter, r *http.Request) {
	var command application.RecordRerunCommand
	if !decodeJSON(w, r, &command) {
		return
	}
	view, err := h.service.RecordRerun(r.Context(), r.PathValue("id"), r.PathValue("deviationID"), command)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, view)
}

func (h *Handler) RequestExtension(w http.ResponseWriter, r *http.Request) {
	var command application.ExtensionRequestCommand
	if !decodeJSON(w, r, &command) {
		return
	}
	view, err := h.service.RequestExtension(r.Context(), r.PathValue("id"), r.PathValue("deviationID"), command)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, view)
}
func (h *Handler) DecideExtension(w http.ResponseWriter, r *http.Request) {
	var command application.ExtensionDecisionCommand
	if !decodeJSON(w, r, &command) {
		return
	}
	view, err := h.service.DecideExtension(r.Context(), r.PathValue("id"), r.PathValue("deviationID"), command)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, view)
}
