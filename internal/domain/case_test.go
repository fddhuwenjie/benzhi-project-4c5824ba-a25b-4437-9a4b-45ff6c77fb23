package domain

import (
	"testing"
	"time"
)

func TestDrillCaseLifecycleAndArchiveImmutability(t *testing.T) {
	now := time.Date(2026, 8, 26, 10, 0, 0, 0, time.UTC)
	c, err := NewDrillCase(NewCaseInput{ID: "case-1", SiteCode: "TX-01", TargetFrequency: "103.7", FallbackPath: "备链", PlannedStartAt: now, LeadEngineer: "甲", ParticipantRoles: []string{"工程师"}, CreatedAt: now})
	if err != nil {
		t.Fatal(err)
	}
	if err := c.SubmitForExecution("甲", now); err != ErrPreflightBlocked {
		t.Fatalf("expected preflight block, got %v", err)
	}
	for _, category := range RequiredPreflightCategories {
		if err := c.RecordPreflight(PreflightInput{ID: category, Category: category, Requirement: "required", Result: PreflightPass, EvidenceRef: "e-" + category, CheckedBy: "甲", At: now}); err != nil {
			t.Fatal(err)
		}
	}
	if err := c.SubmitForExecution("甲", now); err != nil {
		t.Fatal(err)
	}
	for i, definition := range ExecutionPlan {
		if err := c.RecordCheckpoint(CheckpointInput{ID: definition.Code, Code: definition.Code, MeasuredValue: "ok", Unit: "状态", Outcome: OutcomePass, EvidenceRef: "cp", RecordedBy: "甲", At: now.Add(time.Duration(i) * time.Minute)}); err != nil {
			t.Fatal(err)
		}
	}
	if c.Status != StatusReview {
		t.Fatalf("expected review, got %s", c.Status)
	}
	if err := c.ArchiveCase("演练通过", "复核员", now); err != nil {
		t.Fatal(err)
	}
	if c.Status != StatusArchived || c.Archive == nil {
		t.Fatal("archive summary missing")
	}
	if err := c.RecordPreflight(PreflightInput{ID: "late", Category: RequiredPreflightCategories[0], Requirement: "late", Result: PreflightPass, EvidenceRef: "late", CheckedBy: "甲", At: now}); err != ErrArchived {
		t.Fatalf("expected archived rejection, got %v", err)
	}
}

func TestDeviationBlocksExecutionUntilRerun(t *testing.T) {
	now := time.Now().UTC()
	c, err := NewDrillCase(NewCaseInput{ID: "case-2", SiteCode: "TX-02", TargetFrequency: "98.1", FallbackPath: "备链", PlannedStartAt: now, LeadEngineer: "甲", ParticipantRoles: []string{"工程师"}, CreatedAt: now})
	if err != nil {
		t.Fatal(err)
	}
	for _, category := range RequiredPreflightCategories {
		_ = c.RecordPreflight(PreflightInput{ID: category, Category: category, Requirement: "required", Result: PreflightPass, EvidenceRef: "e", CheckedBy: "甲", At: now})
	}
	_ = c.SubmitForExecution("甲", now)
	_ = c.RecordCheckpoint(CheckpointInput{ID: "cp-1", Code: ExecutionPlan[0].Code, MeasuredValue: "ok", Outcome: OutcomePass, EvidenceRef: "e", RecordedBy: "甲", At: now})
	if err := c.RegisterDeviation(DeviationInput{ID: "dev-1", CheckpointID: "cp-1", Severity: "high", Impact: "链路波动", Actor: "甲", At: now}); err != nil {
		t.Fatal(err)
	}
	if err := c.RecordCheckpoint(CheckpointInput{ID: "cp-2", Code: ExecutionPlan[1].Code, MeasuredValue: "ok", Outcome: OutcomePass, EvidenceRef: "e", RecordedBy: "甲", At: now}); err != ErrDeviationBlocked {
		t.Fatalf("expected block, got %v", err)
	}
}
