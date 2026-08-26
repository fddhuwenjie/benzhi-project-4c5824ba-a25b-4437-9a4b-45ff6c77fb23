package storage

import "context"

type Stats struct {
	Cases              int `json:"cases"`
	IdempotencyRecords int `json:"idempotency_records"`
	AuditEvents        int `json:"audit_events"`
}

func (r *FileRepository) Stats(ctx context.Context) (Stats, error) {
	if err := ctx.Err(); err != nil {
		return Stats{}, err
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	stats := Stats{Cases: len(r.cases), IdempotencyRecords: len(r.idempotency)}
	for _, events := range r.audit {
		stats.AuditEvents += len(events)
	}
	return stats, nil
}
