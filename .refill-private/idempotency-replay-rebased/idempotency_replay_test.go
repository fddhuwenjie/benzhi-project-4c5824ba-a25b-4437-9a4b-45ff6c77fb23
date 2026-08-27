package idempotency_replay_rebased_test

import (
	"context"
	"testing"
	"time"

	"benzhi-project-4c5824ba-a25b-4437-9a4b-45ff6c77fb23/internal/domain"
	"benzhi-project-4c5824ba-a25b-4437-9a4b-45ff6c77fb23/internal/storage"
)

func TestRestartReplayKeepsOriginalResponse(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	repository, err := storage.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, time.August, 26, 9, 0, 0, 0, time.UTC)
	drill, err := domain.NewDrillCase(domain.NewCaseInput{
		ID:               "drill-replay",
		SiteCode:         "TX-REPLAY",
		TargetFrequency:  "103.7MHz",
		FallbackPath:     "备用链路-A",
		PlannedStartAt:   now.Add(2 * time.Hour),
		LeadEngineer:     "值班工程师甲",
		ParticipantRoles: []string{"值班工程师甲", "技术负责人乙"},
		CreatedAt:        now,
	})
	if err != nil {
		t.Fatal(err)
	}
	original, err := repository.Create(ctx, drill, "request-create-original")
	if err != nil {
		t.Fatal(err)
	}
	if original.Revision != 1 {
		t.Fatalf("unexpected initial revision: %d", original.Revision)
	}

	_, err = repository.Update(ctx, drill.ID, original.Revision, "request-preflight-later", func(c *domain.DrillCase) error {
		return c.RecordPreflight(domain.PreflightInput{
			ID:          "preflight-personnel",
			Category:    domain.RequiredPreflightCategories[0],
			Requirement: "人员到位",
			Result:      domain.PreflightPass,
			EvidenceRef: "evidence://personnel/1",
			CheckedBy:   "值班工程师甲",
			CheckedAt:   now,
			At:          now.Add(time.Minute),
		})
	})
	if err != nil {
		t.Fatal(err)
	}

	restarted, err := storage.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	replayed, err := restarted.Create(ctx, drill, "request-create-original")
	if err != nil {
		t.Fatal(err)
	}
	if replayed.Revision != original.Revision || len(replayed.PreflightItems) != len(original.PreflightItems) {
		t.Fatalf("idempotency replay changed across restart: original revision=%d preflight=%d, replay revision=%d preflight=%d",
			original.Revision, len(original.PreflightItems), replayed.Revision, len(replayed.PreflightItems))
	}
}
