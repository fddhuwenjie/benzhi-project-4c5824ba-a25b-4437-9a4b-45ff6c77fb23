package domain

import "time"

type CaseStatus string

const (
	StatusDraft       CaseStatus = "draft"
	StatusReady       CaseStatus = "ready"
	StatusExecuting   CaseStatus = "executing"
	StatusRemediation CaseStatus = "remediation"
	StatusRerun       CaseStatus = "rerun"
	StatusReview      CaseStatus = "review"
	StatusArchived    CaseStatus = "archived"
)

type PreflightResult string

const (
	PreflightPending PreflightResult = "pending"
	PreflightPass    PreflightResult = "pass"
	PreflightFail    PreflightResult = "fail"
)

type CheckpointOutcome string

const (
	OutcomePass CheckpointOutcome = "pass"
	OutcomeFail CheckpointOutcome = "fail"
)

type DeviationStatus string

const (
	DeviationOpen      DeviationStatus = "open"
	DeviationContained DeviationStatus = "contained"
	DeviationPlanned   DeviationStatus = "planned"
	DeviationApproved  DeviationStatus = "approved"
	DeviationClosed    DeviationStatus = "closed"
)

type Event struct {
	Type       string         `json:"type"`
	Actor      string         `json:"actor"`
	OccurredAt time.Time      `json:"occurred_at"`
	Details    map[string]any `json:"details,omitempty"`
}

type AuditEvent struct {
	EventID       string    `json:"event_id"`
	DrillCaseID   string    `json:"drill_case_id"`
	RequestID     string    `json:"request_id"`
	Revision      int64     `json:"revision"`
	EventType     string    `json:"event_type"`
	Actor         string    `json:"actor"`
	OccurredAt    time.Time `json:"occurred_at"`
	PayloadDigest string    `json:"payload_digest"`
}

var RequiredPreflightCategories = []string{
	"personnel_confirmation",
	"equipment_status",
	"rollback_path",
	"monitoring_validation",
}

type CheckpointDefinition struct {
	Code     string `json:"code"`
	Sequence int    `json:"sequence"`
	Name     string `json:"name"`
}

var ExecutionPlan = []CheckpointDefinition{
	{Code: "switch_started", Sequence: 1, Name: "切换开始"},
	{Code: "path_transfer", Sequence: 2, Name: "主备链路转换"},
	{Code: "frequency_stable", Sequence: 3, Name: "目标频率稳定"},
	{Code: "monitor_confirmed", Sequence: 4, Name: "监听确认"},
}
