package contextcancellationpropagation

import (
	"context"
	"errors"
	"testing"
	"time"

	"benzhi-project-4c5824ba-a25b-4437-9a4b-45ff6c77fb23/internal/application"
	"benzhi-project-4c5824ba-a25b-4437-9a4b-45ff6c77fb23/internal/domain"
	"benzhi-project-4c5824ba-a25b-4437-9a4b-45ff6c77fb23/internal/storage"
)

type fixedClock struct{ now time.Time }

func (c fixedClock) Now() time.Time { return c.now }

type fixedIDs struct{}

func (fixedIDs) NewID(prefix string) string { return prefix + "-fixed" }

func TestCanceledMutationDoesNotPersist(t *testing.T) {
	root := t.TempDir()
	repository, err := storage.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 8, 26, 9, 0, 0, 0, time.UTC)
	service := application.NewService(repository, fixedClock{now: now}, fixedIDs{})
	created, err := service.CreateCase(context.Background(), application.CreateCaseCommand{
		MutationMeta: application.MutationMeta{RequestID: "create-request", Actor: "lead"},
		SiteCode:     "TX-01", TargetFrequency: "103.7MHz", FallbackPath: "备用链路",
		PlannedStartAt: now, LeadEngineer: "lead", ParticipantRoles: []string{"值班工程师"},
	})
	if err != nil {
		t.Fatal(err)
	}

	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = service.RecordPreflight(canceled, created.Case.ID, application.RecordPreflightCommand{
		MutationMeta: application.MutationMeta{RequestID: "canceled-request", ExpectedRevision: created.Case.Revision, Actor: "operator"},
		Category:     domain.RequiredPreflightCategories[0], Requirement: "人员确认", Result: string(domain.PreflightPass),
		EvidenceRef: "ev-canceled", CheckedAt: now,
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled mutation returned %v instead of context.Canceled", err)
	}

	current, err := repository.Get(context.Background(), created.Case.ID)
	if err != nil {
		t.Fatal(err)
	}
	if current.Revision != created.Case.Revision || len(current.PreflightItems) != 0 {
		t.Fatalf("canceled mutation persisted state: revision=%d preflight=%d", current.Revision, len(current.PreflightItems))
	}
}
