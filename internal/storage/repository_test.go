package storage

import (
	"context"
	"testing"
	"time"

	"benzhi-project-4c5824ba-a25b-4437-9a4b-45ff6c77fb23/internal/domain"
)

func TestRepositoryPersistsIdempotencyAndRevision(t *testing.T) {
	root := t.TempDir()
	r, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	c, err := domain.NewDrillCase(domain.NewCaseInput{ID: "case", SiteCode: "TX", TargetFrequency: "100", FallbackPath: "备链", PlannedStartAt: now, LeadEngineer: "甲", ParticipantRoles: []string{"工程师"}, CreatedAt: now})
	if err != nil {
		t.Fatal(err)
	}
	saved, err := r.Create(context.Background(), c, "create-1")
	if err != nil {
		t.Fatal(err)
	}
	repeated, err := r.Create(context.Background(), c, "create-1")
	if err != nil {
		t.Fatal(err)
	}
	if repeated.Revision != saved.Revision {
		t.Fatalf("idempotent revision changed: %d vs %d", repeated.Revision, saved.Revision)
	}
	if _, err := r.Update(context.Background(), "case", 99, "bad-rev", func(c *domain.DrillCase) error { return nil }); err != domain.ErrConflict {
		t.Fatalf("expected conflict, got %v", err)
	}
	updated, err := r.Update(context.Background(), "case", 1, "update-1", func(c *domain.DrillCase) error {
		return c.RecordPreflight(domain.PreflightInput{ID: "pf", Category: domain.RequiredPreflightCategories[0], Requirement: "required", Result: domain.PreflightPass, EvidenceRef: "ev", CheckedBy: "甲", At: now})
	})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Revision != 2 {
		t.Fatalf("expected revision 2, got %d", updated.Revision)
	}
	reopened, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	recovered, err := reopened.Get(context.Background(), "case")
	if err != nil {
		t.Fatal(err)
	}
	if recovered.Revision != 2 || len(recovered.PreflightItems) != 1 {
		t.Fatalf("recovery mismatch: rev=%d preflight=%d", recovered.Revision, len(recovered.PreflightItems))
	}
	audit, err := reopened.Audit(context.Background(), "case")
	if err != nil {
		t.Fatal(err)
	}
	if len(audit) < 2 {
		t.Fatalf("expected audit events, got %d", len(audit))
	}
}
