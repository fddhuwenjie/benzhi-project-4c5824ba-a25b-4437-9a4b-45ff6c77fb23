package archive_summary_cache_alias_test

import (
	"context"
	"encoding/json"
	"testing"

	"benzhi-project-4c5824ba-a25b-4437-9a4b-45ff6c77fb23/internal/application"
	"benzhi-project-4c5824ba-a25b-4437-9a4b-45ff6c77fb23/internal/domain"
)

type archiveRepository struct {
	drill *domain.DrillCase
}

func (r *archiveRepository) Create(context.Context, *domain.DrillCase, string) (*domain.DrillCase, error) {
	return nil, domain.ErrInvalidState
}

func (r *archiveRepository) Update(context.Context, string, int64, string, func(*domain.DrillCase) error) (*domain.DrillCase, error) {
	return nil, domain.ErrInvalidState
}

func (r *archiveRepository) Get(context.Context, string) (*domain.DrillCase, error) {
	raw, err := json.Marshal(r.drill)
	if err != nil {
		return nil, err
	}
	var cloned domain.DrillCase
	if err := json.Unmarshal(raw, &cloned); err != nil {
		return nil, err
	}
	return &cloned, nil
}

func (r *archiveRepository) List(context.Context) ([]*domain.DrillCase, error) {
	return []*domain.DrillCase{r.drill}, nil
}

func (r *archiveRepository) Audit(context.Context, string) ([]domain.AuditEvent, error) {
	return nil, nil
}

func TestArchiveSummaryCacheIsolation(t *testing.T) {
	repository := &archiveRepository{drill: &domain.DrillCase{
		ID:     "drill-archive-cache",
		Status: domain.StatusArchived,
		Archive: &domain.ArchiveSummary{
			CaseID:          "drill-archive-cache",
			FinalConclusion: "演练通过",
			EvidenceIndex: []domain.EvidenceIndexEntry{{
				SourceID:    "checkpoint-1",
				EvidenceRef: "evidence://original",
			}},
		},
	}}
	service := application.NewService(repository, nil, nil)

	first, err := service.ArchiveSummary(context.Background(), repository.drill.ID)
	if err != nil {
		t.Fatal(err)
	}
	first.FinalConclusion = "调用方临时展示值"
	first.EvidenceIndex[0].EvidenceRef = "evidence://caller-mutated"

	second, err := service.ArchiveSummary(context.Background(), repository.drill.ID)
	if err != nil {
		t.Fatal(err)
	}
	if second.FinalConclusion != "演练通过" || second.EvidenceIndex[0].EvidenceRef != "evidence://original" {
		t.Fatalf("archive summary cache leaked caller mutation: conclusion=%q evidence=%q", second.FinalConclusion, second.EvidenceIndex[0].EvidenceRef)
	}
}
