package auditlogrotation_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"benzhi-project-4c5824ba-a25b-4437-9a4b-45ff6c77fb23/internal/domain"
	"benzhi-project-4c5824ba-a25b-4437-9a4b-45ff6c77fb23/internal/storage"
)

func TestAuditLogRotationKeepsCommittedEventsDiscoverable(t *testing.T) {
	root := t.TempDir()
	repository, err := storage.Open(root)
	if err != nil {
		t.Fatalf("open repository: %v", err)
	}

	now := time.Date(2026, time.August, 26, 10, 0, 0, 0, time.UTC)
	drill, err := domain.NewDrillCase(domain.NewCaseInput{
		ID:               "drill-rotation",
		SiteCode:         "TX-ROTATION",
		TargetFrequency:  "103.7MHz",
		FallbackPath:     "backup-link-a",
		PlannedStartAt:   now.Add(time.Hour),
		LeadEngineer:     "engineer-a",
		ParticipantRoles: []string{"operator", "reviewer"},
		CreatedAt:        now,
	})
	if err != nil {
		t.Fatalf("new drill: %v", err)
	}
	if _, err := repository.Create(context.Background(), drill, "request-create"); err != nil {
		t.Fatalf("create drill: %v", err)
	}

	auditPath := filepath.Join(root, "audit.jsonl")
	rotatedPath := filepath.Join(root, "audit.rotated.jsonl")
	if err := os.Rename(auditPath, rotatedPath); err != nil {
		t.Fatalf("rotate audit log: %v", err)
	}
	existing, err := os.ReadFile(rotatedPath)
	if err != nil {
		t.Fatalf("read rotated audit log: %v", err)
	}
	if err := os.WriteFile(auditPath, existing, 0o640); err != nil {
		t.Fatalf("install replacement audit log: %v", err)
	}

	_, err = repository.Update(context.Background(), drill.ID, 1, "request-preflight", func(c *domain.DrillCase) error {
		return c.RecordPreflight(domain.PreflightInput{
			ID:          "preflight-personnel",
			Category:    "personnel_confirmation",
			Requirement: "人员到位",
			Result:      domain.PreflightPass,
			EvidenceRef: "evidence-personnel",
			CheckedBy:   "engineer-a",
			CheckedAt:   now.Add(time.Hour),
			At:          now.Add(time.Hour),
		})
	})
	if err != nil {
		t.Fatalf("commit after rotation: %v", err)
	}

	restarted, err := storage.Open(root)
	if err != nil {
		t.Fatalf("audit log rotation lost committed events: restart repository: %v", err)
	}
	events, err := restarted.Audit(context.Background(), drill.ID)
	if err != nil {
		t.Fatalf("read audit timeline: %v", err)
	}
	if len(events) != 2 {
		t.Fatalf("audit log rotation lost committed events: got %d events, want 2", len(events))
	}
}
