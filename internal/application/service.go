package application

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"time"

	"benzhi-project-4c5824ba-a25b-4437-9a4b-45ff6c77fb23/internal/domain"
)

// mutationContext returns the context that should be used for repository write
// operations. It preserves the caller's cancellation and deadline signals so
// that a request arriving with an already-canceled or expired context is
// rejected before any state, idempotency record, snapshot, or audit side
// effect is produced. A nil context is normalized to Background to avoid
// panics in downstream code that does not expect nil.
func mutationContext(ctx context.Context) context.Context {
	if ctx == nil {
		return context.Background()
	}
	return ctx
}

type Service struct {
	repository Repository
	clock      Clock
	ids        IDGenerator
}

func NewService(repository Repository, clock Clock, ids IDGenerator) *Service {
	if clock == nil {
		clock = SystemClock{}
	}
	if ids == nil {
		ids = RandomIDs{}
	}
	return &Service{repository: repository, clock: clock, ids: ids}
}

type RandomIDs struct{}

func (RandomIDs) NewID(prefix string) string {
	var raw [12]byte
	if _, err := rand.Read(raw[:]); err != nil {
		panic(err)
	}
	return prefix + "_" + hex.EncodeToString(raw[:])
}

type CaseView struct {
	Case                    *domain.DrillCase `json:"case"`
	Blockers                []string          `json:"preflight_blockers"`
	Completed               int               `json:"checkpoint_completed"`
	Total                   int               `json:"checkpoint_total"`
	ReadOnly                bool              `json:"read_only"`
	PreflightBlockerDetails map[string]string `json:"preflight_blocker_details,omitempty"`
	BlockingCount           int               `json:"blocking_count"`
	OverdueDeviationCount   int               `json:"overdue_deviation_count"`
}

func makeView(c *domain.DrillCase) CaseView {
	completed, total := c.CheckpointProgress()
	details := c.DynamicPreflightBlockers(time.Now().UTC())
	return CaseView{Case: c, Blockers: c.PreflightBlockers(), PreflightBlockerDetails: details, BlockingCount: len(details), OverdueDeviationCount: c.OverdueDeviationCount(time.Now().UTC()), Completed: completed, Total: total, ReadOnly: c.Status == domain.StatusArchived}
}
