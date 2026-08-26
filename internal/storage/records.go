package storage

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"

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
	raw, err := json.Marshal(source)
	if err != nil {
		return nil, err
	}
	var cloned domain.DrillCase
	if err := json.Unmarshal(raw, &cloned); err != nil {
		return nil, err
	}
	cloned.PendingEvents = nil
	return &cloned, nil
}
