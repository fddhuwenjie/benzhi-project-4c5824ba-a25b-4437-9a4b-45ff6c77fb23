package application

import (
	"context"
	"time"

	"benzhi-project-4c5824ba-a25b-4437-9a4b-45ff6c77fb23/internal/domain"
)

type Repository interface {
	Create(ctx context.Context, drill *domain.DrillCase, requestID string) (*domain.DrillCase, error)
	Update(ctx context.Context, id string, expectedRevision int64, requestID string, mutate func(*domain.DrillCase) error) (*domain.DrillCase, error)
	Get(ctx context.Context, id string) (*domain.DrillCase, error)
	List(ctx context.Context) ([]*domain.DrillCase, error)
	Audit(ctx context.Context, id string) ([]domain.AuditEvent, error)
}

type Clock interface{ Now() time.Time }
type IDGenerator interface{ NewID(prefix string) string }

type SystemClock struct{}

func (SystemClock) Now() time.Time { return time.Now().UTC() }

type MutationMeta struct {
	RequestID        string `json:"request_id"`
	ExpectedRevision int64  `json:"expected_revision"`
	Actor            string `json:"actor"`
}

func (m MutationMeta) validate(requireRevision bool) error {
	if m.RequestID == "" {
		return &domain.RuleError{Code: "request_id_required", Message: "request_id 不能为空"}
	}
	if m.Actor == "" {
		return &domain.RuleError{Code: "actor_required", Message: "actor 不能为空"}
	}
	if requireRevision && m.ExpectedRevision < 1 {
		return &domain.RuleError{Code: "expected_revision_required", Message: "expected_revision 必须大于零"}
	}
	return nil
}
