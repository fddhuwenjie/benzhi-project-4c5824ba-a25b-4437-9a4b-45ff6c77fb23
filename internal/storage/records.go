package storage

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"time"

	"benzhi-project-4c5824ba-a25b-4437-9a4b-45ff6c77fb23/internal/domain"
)

type logRecord struct {
	Audit    domain.AuditEvent `json:"audit"`
	Payload  json.RawMessage   `json:"payload"`
	Snapshot *domain.DrillCase `json:"snapshot"`
}

type idempotencyRecord struct {
	RequestID string            `json:"request_id"`
	CaseID    string            `json:"case_id"`
	Revision  int64             `json:"revision"`
	Response  *domain.DrillCase `json:"response"`
}

func digestPayload(payload []byte) string {
	sum := sha256.Sum256(payload)
	return hex.EncodeToString(sum[:])
}

func cloneCase(source *domain.DrillCase) (*domain.DrillCase, error) {
	cloned := *source
	cloned.ArchivedAt = cloneTime(source.ArchivedAt)
	cloned.ParticipantRoles = cloneValues(source.ParticipantRoles)
	cloned.PreflightItems = cloneValues(source.PreflightItems)
	cloned.Checkpoints = cloneValues(source.Checkpoints)
	cloned.Deviations = cloneDeviations(source.Deviations)
	cloned.StatusHistory = cloneValues(source.StatusHistory)
	cloned.PauseHistory = cloneValues(source.PauseHistory)
	if source.Pause != nil {
		pause := *source.Pause
		cloned.Pause = &pause
	}
	if source.Archive != nil {
		archive := *source.Archive
		archive.StatusHistory = cloneValues(source.Archive.StatusHistory)
		archive.PreflightResults = cloneValues(source.Archive.PreflightResults)
		archive.ExecutionResults = cloneValues(source.Archive.ExecutionResults)
		archive.DeviationResults = cloneDeviations(source.Archive.DeviationResults)
		archive.EvidenceIndex = cloneValues(source.Archive.EvidenceIndex)
		archive.PauseHistory = cloneValues(source.Archive.PauseHistory)
		cloned.Archive = &archive
	}
	cloned.PendingEvents = nil
	return &cloned, nil
}

func cloneDeviations(source []domain.Deviation) []domain.Deviation {
	cloned := cloneValues(source)
	for i := range source {
		cloned[i].DueAt = cloneTime(source[i].DueAt)
		cloned[i].ApprovedAt = cloneTime(source[i].ApprovedAt)
		cloned[i].ClosedAt = cloneTime(source[i].ClosedAt)
		cloned[i].TargetCheckpoints = cloneValues(source[i].TargetCheckpoints)
		cloned[i].RerunResults = cloneValues(source[i].RerunResults)
		cloned[i].Standards = cloneStandards(source[i].Standards)
		if source[i].Extension != nil {
			extension := *source[i].Extension
			extension.DecidedAt = cloneTime(source[i].Extension.DecidedAt)
			cloned[i].Extension = &extension
		}
	}
	return cloned
}

func cloneTime(source *time.Time) *time.Time {
	if source == nil {
		return nil
	}
	cloned := *source
	return &cloned
}

func cloneStandards(source map[string]domain.RerunStandard) map[string]domain.RerunStandard {
	if source == nil {
		return nil
	}
	cloned := make(map[string]domain.RerunStandard, len(source))
	for k, v := range source {
		cloned[k] = v
	}
	return cloned
}

func cloneValues[T any](source []T) []T {
	if source == nil {
		return nil
	}
	return append(make([]T, 0, len(source)), source...)
}
