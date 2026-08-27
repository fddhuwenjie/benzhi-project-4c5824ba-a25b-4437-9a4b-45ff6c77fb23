package canceledreadquerycontext_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"benzhi-project-4c5824ba-a25b-4437-9a4b-45ff6c77fb23/internal/application"
	"benzhi-project-4c5824ba-a25b-4437-9a4b-45ff6c77fb23/internal/domain"
)

type cancellationRepository struct {
	drill *domain.DrillCase
}

func (r *cancellationRepository) Create(ctx context.Context, drill *domain.DrillCase, requestID string) (*domain.DrillCase, error) {
	return nil, errors.New("unexpected Create")
}

func (r *cancellationRepository) Update(ctx context.Context, id string, revision int64, requestID string, mutate func(*domain.DrillCase) error) (*domain.DrillCase, error) {
	return nil, errors.New("unexpected Update")
}

func (r *cancellationRepository) Get(ctx context.Context, id string) (*domain.DrillCase, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return r.drill, nil
}

func (r *cancellationRepository) List(ctx context.Context) ([]*domain.DrillCase, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return []*domain.DrillCase{r.drill}, nil
}

func (r *cancellationRepository) Audit(ctx context.Context, id string) ([]domain.AuditEvent, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return []domain.AuditEvent{{EventID: "evt-1", DrillCaseID: id, Revision: 1}}, nil
}

func TestCanceledReadQueriesPreserveContext(t *testing.T) {
	now := time.Date(2026, 8, 26, 9, 0, 0, 0, time.UTC)
	repository := &cancellationRepository{drill: &domain.DrillCase{
		ID:        "drill-context",
		SiteCode:  "TX-CONTEXT",
		Status:    domain.StatusArchived,
		Revision:  1,
		CreatedAt: now,
		Archive:   &domain.ArchiveSummary{CaseID: "drill-context"},
	}}
	service := application.NewService(repository, nil, nil)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	var failures []string
	if _, err := service.GetCase(ctx, repository.drill.ID); !errors.Is(err, context.Canceled) {
		failures = append(failures, "GetCase")
	}
	if _, err := service.ListCases(ctx); !errors.Is(err, context.Canceled) {
		failures = append(failures, "ListCases")
	}
	if _, err := service.AuditTimeline(ctx, repository.drill.ID); !errors.Is(err, context.Canceled) {
		failures = append(failures, "AuditTimeline")
	}
	if _, err := service.ArchiveSummary(ctx, repository.drill.ID); !errors.Is(err, context.Canceled) {
		failures = append(failures, "ArchiveSummary")
	}
	if len(failures) != 0 {
		t.Fatalf("canceled read queries reached repository and returned success: %v", failures)
	}
}
