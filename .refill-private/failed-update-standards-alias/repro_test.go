package failed_update_standards_alias_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"benzhi-project-4c5824ba-a25b-4437-9a4b-45ff6c77fb23/internal/domain"
	"benzhi-project-4c5824ba-a25b-4437-9a4b-45ff6c77fb23/internal/storage"
)

func TestFailedUpdateDoesNotLeakRerunStandards(t *testing.T) {
	repository, err := storage.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 8, 26, 10, 0, 0, 0, time.UTC)
	drill := &domain.DrillCase{
		ID:              "case-standards",
		SiteCode:        "TX-01",
		TargetFrequency: "103.7MHz",
		FallbackPath:    "backup-a",
		PlannedStartAt:  now,
		PlannedEndAt:    now.Add(time.Hour),
		LeadEngineer:    "engineer-a",
		Status:          domain.StatusRemediation,
		Deviations: []domain.Deviation{{
			ID: "dev-1",
			Standards: map[string]domain.RerunStandard{
				"frequency_stable": {Metric: "frequency", Operator: "<=", Threshold: 0.1, Unit: "MHz"},
			},
		}},
		PendingEvents: []domain.Event{{Type: "case_created", Actor: "engineer-a", OccurredAt: now}},
	}
	if _, err := repository.Create(context.Background(), drill, "create-standards"); err != nil {
		t.Fatal(err)
	}

	rejected := errors.New("reject mutation")
	_, err = repository.Update(context.Background(), drill.ID, 1, "failed-update", func(working *domain.DrillCase) error {
		standard := working.Deviations[0].Standards["frequency_stable"]
		standard.Threshold = 9.9
		working.Deviations[0].Standards["frequency_stable"] = standard
		return rejected
	})
	if !errors.Is(err, rejected) {
		t.Fatalf("expected rejected mutation, got %v", err)
	}

	stored, err := repository.Get(context.Background(), drill.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got := stored.Deviations[0].Standards["frequency_stable"].Threshold; got != 0.1 {
		t.Fatalf("failed update leaked rerun standards mutation: got threshold %.1f", got)
	}
}
