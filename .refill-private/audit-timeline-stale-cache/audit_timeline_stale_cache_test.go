package audit_timeline_stale_cache_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"benzhi-project-4c5824ba-a25b-4437-9a4b-45ff6c77fb23/internal/application"
	"benzhi-project-4c5824ba-a25b-4437-9a4b-45ff6c77fb23/internal/domain"
	httpapi "benzhi-project-4c5824ba-a25b-4437-9a4b-45ff6c77fb23/internal/http"
	"benzhi-project-4c5824ba-a25b-4437-9a4b-45ff6c77fb23/internal/storage"
)

type auditResponse struct {
	Items []domain.AuditEvent `json:"items"`
}

func TestAuditTimelineRefreshesAfterCommittedMutation(t *testing.T) {
	repository, err := storage.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(httpapi.NewHandler(application.NewService(repository, nil, nil)))
	t.Cleanup(server.Close)

	planned := time.Now().UTC().Add(time.Hour).Truncate(time.Second)
	created := postJSON[application.CaseView](t, server.URL+"/api/drills", map[string]any{
		"request_id":       "create-audit-cache-case",
		"actor":            "值班工程师",
		"site_code":        "TX-AUDIT-CACHE",
		"target_frequency": "103.7MHz",
		"fallback_path":    "备用链路-A",
		"planned_start_at": planned,
		"lead_engineer":    "值班工程师",
		"participant_roles": []string{
			"值班工程师",
		},
	}, http.StatusCreated)
	caseID := created.Case.ID

	first := getAudit(t, server.URL+"/api/drills/"+caseID+"/audit")
	if len(first.Items) != 1 || first.Items[0].Revision != 1 {
		t.Fatalf("unexpected initial audit timeline: %+v", first.Items)
	}

	postJSON[application.CaseView](t, server.URL+"/api/drills/"+caseID+"/preflight", map[string]any{
		"request_id":        "record-audit-cache-preflight",
		"expected_revision": created.Case.Revision,
		"actor":             "值班工程师",
		"category":          domain.RequiredPreflightCategories[0],
		"requirement":       "确认演练人员到位",
		"result":            domain.PreflightPass,
		"evidence_ref":      "evidence-personnel-1",
		"checked_at":        planned,
	}, http.StatusOK)

	second := getAudit(t, server.URL+"/api/drills/"+caseID+"/audit")
	if len(second.Items) != 2 || second.Items[1].Revision != 2 || second.Items[1].EventType != "preflight_recorded" {
		t.Fatalf("audit timeline cache did not observe committed revision: %+v", second.Items)
	}
}

func postJSON[T any](t *testing.T, url string, body any, wantStatus int) T {
	t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	response, err := http.Post(url, "application/json", bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != wantStatus {
		t.Fatalf("POST %s returned %d, want %d", url, response.StatusCode, wantStatus)
	}
	var decoded T
	if err := json.NewDecoder(response.Body).Decode(&decoded); err != nil {
		t.Fatal(err)
	}
	return decoded
}

func getAudit(t *testing.T, url string) auditResponse {
	t.Helper()
	response, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatal(fmt.Errorf("GET %s returned %d", url, response.StatusCode))
	}
	var decoded auditResponse
	if err := json.NewDecoder(response.Body).Decode(&decoded); err != nil {
		t.Fatal(err)
	}
	return decoded
}
