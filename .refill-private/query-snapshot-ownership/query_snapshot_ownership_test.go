package querysnapshotownership_test

import (
	"context"
	"testing"
	"time"

	"benzhi-project-4c5824ba-a25b-4437-9a4b-45ff6c77fb23/internal/application"
	"benzhi-project-4c5824ba-a25b-4437-9a4b-45ff6c77fb23/internal/domain"
	"benzhi-project-4c5824ba-a25b-4437-9a4b-45ff6c77fb23/internal/storage"
)

func TestQuerySnapshotsRemainOwnedByRepository(t *testing.T) {
	ctx := context.Background()
	repository, err := storage.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, time.August, 26, 8, 0, 0, 0, time.UTC)
	createCase(t, repository, "case-get", "request-get", "103.7MHz", "主备链路 A", now)
	createCase(t, repository, "case-list", "request-list", "104.2MHz", "主备链路 B", now.Add(2*time.Hour))
	service := application.NewService(repository, nil, nil)

	first, err := service.GetCase(ctx, "case-get")
	if err != nil {
		t.Fatal(err)
	}
	first.Case.TargetFrequency = "99.9MHz"
	first.Case.ParticipantRoles[0] = "未授权角色"

	again, err := service.GetCase(ctx, "case-get")
	if err != nil {
		t.Fatal(err)
	}
	if again.Case.TargetFrequency != "103.7MHz" || again.Case.ParticipantRoles[0] != "值班工程师" {
		t.Errorf("repository query leaked caller mutation through Get: frequency=%q role=%q", again.Case.TargetFrequency, again.Case.ParticipantRoles[0])
	}

	listed, err := service.ListCases(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, view := range listed {
		if view.Case.ID == "case-list" {
			view.Case.FallbackPath = "被调用方覆盖的链路"
			view.Case.ParticipantRoles[0] = "外部观察者"
		}
	}

	afterList, err := service.GetCase(ctx, "case-list")
	if err != nil {
		t.Fatal(err)
	}
	if afterList.Case.FallbackPath != "主备链路 B" || afterList.Case.ParticipantRoles[0] != "值班工程师" {
		t.Errorf("repository query leaked caller mutation through List: fallback=%q role=%q", afterList.Case.FallbackPath, afterList.Case.ParticipantRoles[0])
	}
}

func createCase(t *testing.T, repository *storage.FileRepository, id, requestID, frequency, fallback string, start time.Time) {
	t.Helper()
	drill, err := domain.NewDrillCase(domain.NewCaseInput{
		ID:               id,
		SiteCode:         "TX-OWNERSHIP",
		TargetFrequency:  frequency,
		FallbackPath:     fallback,
		PlannedStartAt:   start,
		PlannedEndAt:     start.Add(time.Hour),
		LeadEngineer:     "值班工程师",
		ParticipantRoles: []string{"值班工程师", "技术负责人"},
		CreatedAt:        start.Add(-time.Hour),
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repository.Create(context.Background(), drill, requestID); err != nil {
		t.Fatal(err)
	}
}
