package mutation_conflict_error_chain_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"benzhi-project-4c5824ba-a25b-4437-9a4b-45ff6c77fb23/internal/application"
	"benzhi-project-4c5824ba-a25b-4437-9a4b-45ff6c77fb23/internal/domain"
	httpapi "benzhi-project-4c5824ba-a25b-4437-9a4b-45ff6c77fb23/internal/http"
	"benzhi-project-4c5824ba-a25b-4437-9a4b-45ff6c77fb23/internal/storage"
)

func TestMutationConflictPreservesErrorChainAcrossRoutes(t *testing.T) {
	repository, err := storage.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, time.August, 26, 8, 0, 0, 0, time.UTC)
	drill, err := domain.NewDrillCase(domain.NewCaseInput{
		ID: "case-error-chain", SiteCode: "TX-01", TargetFrequency: "102.6MHz",
		FallbackPath: "备用链路", PlannedStartAt: now.Add(time.Hour),
		LeadEngineer: "值班工程师", ParticipantRoles: []string{"复核员"}, CreatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = repository.Create(context.Background(), drill, "create-case"); err != nil {
		t.Fatal(err)
	}
	handler := httpapi.NewHandler(application.NewService(repository, nil, nil))

	routes := []string{
		"/api/drills/case-error-chain/preflight",
		"/api/drills/case-error-chain/submit",
		"/api/drills/case-error-chain/checkpoints",
		"/api/drills/case-error-chain/checkpoints/cp-missing/correct",
		"/api/drills/case-error-chain/deviations",
		"/api/drills/case-error-chain/deviations/dev-missing/contain",
		"/api/drills/case-error-chain/deviations/dev-missing/plan",
	}
	for i, route := range routes {
		body := `{"request_id":"stale-` + string(rune('a'+i)) + `","expected_revision":2,"actor":"值班工程师"}`
		request := httptest.NewRequest(http.MethodPost, route, strings.NewReader(body))
		request.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != http.StatusConflict {
			t.Errorf("lost repository conflict identity on %s: got status %d, want %d; body=%s", route, response.Code, http.StatusConflict, response.Body.String())
		}
	}
}
