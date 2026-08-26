package domain

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

type DrillCase struct {
	ID               string                `json:"id"`
	SiteCode         string                `json:"site_code"`
	TargetFrequency  string                `json:"target_frequency"`
	FallbackPath     string                `json:"fallback_path"`
	PlannedStartAt   time.Time             `json:"planned_start_at"`
	PlannedEndAt     time.Time             `json:"planned_end_at,omitempty"`
	LeadEngineer     string                `json:"lead_engineer"`
	ParticipantRoles []string              `json:"participant_roles"`
	Status           CaseStatus            `json:"status"`
	Revision         int64                 `json:"revision"`
	CreatedAt        time.Time             `json:"created_at"`
	ArchivedAt       *time.Time            `json:"archived_at,omitempty"`
	PreflightItems   []PreflightItem       `json:"preflight_items"`
	Checkpoints      []ExecutionCheckpoint `json:"checkpoints"`
	Deviations       []Deviation           `json:"deviations"`
	StatusHistory    []StatusTransition    `json:"status_history"`
	Archive          *ArchiveSummary       `json:"archive,omitempty"`
	Pause            *PauseState           `json:"pause,omitempty"`
	PauseHistory     []PauseInterval       `json:"pause_history,omitempty"`
	PendingEvents    []Event               `json:"-"`
}

type StatusTransition struct {
	From       CaseStatus `json:"from"`
	To         CaseStatus `json:"to"`
	Actor      string     `json:"actor"`
	OccurredAt time.Time  `json:"occurred_at"`
	Reason     string     `json:"reason"`
}

type NewCaseInput struct {
	ID               string
	SiteCode         string
	TargetFrequency  string
	FallbackPath     string
	PlannedStartAt   time.Time
	PlannedEndAt     time.Time
	LeadEngineer     string
	ParticipantRoles []string
	CreatedAt        time.Time
}

func NewDrillCase(in NewCaseInput) (*DrillCase, error) {
	if strings.TrimSpace(in.ID) == "" || strings.TrimSpace(in.SiteCode) == "" || strings.TrimSpace(in.TargetFrequency) == "" {
		return nil, rule("required_fields", "个案 ID、站点标识和目标频率不能为空")
	}
	if strings.TrimSpace(in.FallbackPath) == "" || strings.TrimSpace(in.LeadEngineer) == "" {
		return nil, rule("required_fields", "备用链路和负责人不能为空")
	}
	if in.PlannedStartAt.IsZero() || len(in.ParticipantRoles) == 0 {
		return nil, rule("required_fields", "计划窗口和参与角色不能为空")
	}
	site := strings.TrimSpace(in.SiteCode)
	freq := strings.TrimSpace(in.TargetFrequency)
	fallback := strings.TrimSpace(in.FallbackPath)
	if len([]rune(site)) > 64 || len([]rune(fallback)) > 128 || len([]rune(freq)) > 32 {
		return nil, rule("field_length", "站点标识、目标频率或备用链路长度超限")
	}
	if !regexp.MustCompile(`^[0-9]{2,3}(?:\.[0-9]{1,3})?\s*(?:(?:MHz|kHz))?$`).MatchString(freq) {
		return nil, rule("frequency_format", "目标频率必须为数字加 MHz 或 kHz，例如 103.7MHz")
	}
	end := in.PlannedEndAt
	if end.IsZero() {
		end = in.PlannedStartAt.Add(time.Hour)
	}
	if !end.After(in.PlannedStartAt) {
		return nil, rule("planned_window", "计划结束时间必须晚于开始时间")
	}
	c := &DrillCase{
		ID: in.ID, SiteCode: site, TargetFrequency: freq,
		FallbackPath: fallback, PlannedStartAt: in.PlannedStartAt.UTC(), PlannedEndAt: end.UTC(),
		LeadEngineer: strings.TrimSpace(in.LeadEngineer), ParticipantRoles: cleanStrings(in.ParticipantRoles),
		Status: StatusDraft, Revision: 0, CreatedAt: in.CreatedAt.UTC(),
		PreflightItems: make([]PreflightItem, 0), Checkpoints: make([]ExecutionCheckpoint, 0),
		Deviations: make([]Deviation, 0), StatusHistory: make([]StatusTransition, 0),
	}
	c.emit("case_created", c.LeadEngineer, in.CreatedAt, map[string]any{"site_code": c.SiteCode})
	return c, nil
}

func cleanStrings(values []string) []string {
	out := make([]string, 0, len(values))
	seen := map[string]bool{}
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value != "" && !seen[value] {
			seen[value] = true
			out = append(out, value)
		}
	}
	return out
}

func (c *DrillCase) ensureMutable() error {
	if c.Status == StatusArchived || c.ArchivedAt != nil {
		return ErrArchived
	}
	return nil
}

func (c *DrillCase) transition(to CaseStatus, actor, reason string, at time.Time) {
	from := c.Status
	c.Status = to
	c.StatusHistory = append(c.StatusHistory, StatusTransition{From: from, To: to, Actor: actor, Reason: reason, OccurredAt: at.UTC()})
	c.emit("status_changed", actor, at, map[string]any{"from": from, "to": to, "reason": reason})
}

func (c *DrillCase) emit(kind, actor string, at time.Time, details map[string]any) {
	c.PendingEvents = append(c.PendingEvents, Event{Type: kind, Actor: strings.TrimSpace(actor), OccurredAt: at.UTC(), Details: details})
}

func (c *DrillCase) PullEvents() []Event {
	events := append([]Event(nil), c.PendingEvents...)
	c.PendingEvents = nil
	return events
}

func (c *DrillCase) Validate() error {
	if c.ID == "" || c.Revision < 0 {
		return fmt.Errorf("%w: 快照身份或修订号无效", ErrInvalid)
	}
	if c.Status == StatusArchived && (c.ArchivedAt == nil || c.Archive == nil) {
		return fmt.Errorf("%w: 封存快照不完整", ErrInvalid)
	}
	return nil
}
