package commitpublication_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"benzhi-project-4c5824ba-a25b-4437-9a4b-45ff6c77fb23/internal/domain"
	"benzhi-project-4c5824ba-a25b-4437-9a4b-45ff6c77fb23/internal/storage"
)

func TestFailedIdempotencyWriteDoesNotPublishCommit(t *testing.T) {
	root := t.TempDir()
	repository, err := storage.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, time.August, 26, 10, 0, 0, 0, time.UTC)
	drill, err := domain.NewDrillCase(domain.NewCaseInput{
		ID:               "case-publication-boundary",
		SiteCode:         "TX-17",
		TargetFrequency:  "103.7MHz",
		FallbackPath:     "备用光纤链路",
		PlannedStartAt:   now,
		PlannedEndAt:     now.Add(2 * time.Hour),
		LeadEngineer:     "值班工程师",
		ParticipantRoles: []string{"值班工程师"},
		CreatedAt:        now,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repository.Create(context.Background(), drill, "create-publication-boundary"); err != nil {
		t.Fatal(err)
	}
	beforeAudit, err := repository.Audit(context.Background(), drill.ID)
	if err != nil {
		t.Fatal(err)
	}

	idempotencyDir := filepath.Join(root, "idempotency")
	if err := os.Rename(idempotencyDir, filepath.Join(root, "idempotency-saved")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(idempotencyDir, []byte("resource replaced by regular file"), 0o600); err != nil {
		t.Fatal(err)
	}

	_, err = repository.Update(context.Background(), drill.ID, 1, "preflight-publication-boundary", func(c *domain.DrillCase) error {
		return c.RecordPreflight(domain.PreflightInput{
			ID:          "preflight-publication-boundary",
			Category:    domain.RequiredPreflightCategories[0],
			Requirement: "确认人员到位",
			Result:      domain.PreflightPass,
			EvidenceRef: "evidence://personnel/17",
			CheckedBy:   "值班工程师",
			CheckedAt:   now,
			At:          now,
		})
	})
	if err == nil {
		t.Fatal("expected idempotency persistence failure")
	}

	visible, err := repository.Get(context.Background(), drill.ID)
	if err != nil {
		t.Fatal(err)
	}
	afterAudit, err := repository.Audit(context.Background(), drill.ID)
	if err != nil {
		t.Fatal(err)
	}
	if visible.Revision != 1 || len(visible.PreflightItems) != 0 || len(afterAudit) != len(beforeAudit) {
		t.Fatalf("failed commit leaked revision into live repository: revision=%d preflight_items=%d audit_events=%d", visible.Revision, len(visible.PreflightItems), len(afterAudit))
	}
}
