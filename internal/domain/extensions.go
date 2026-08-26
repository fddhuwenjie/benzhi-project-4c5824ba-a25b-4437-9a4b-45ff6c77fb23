package domain

import (
	"strconv"
	"strings"
	"time"
)

type PauseState struct {
	Reason         string    `json:"reason"`
	Impact         string    `json:"impact"`
	Control        string    `json:"control"`
	PausedAt       time.Time `json:"paused_at"`
	NextCheckpoint string    `json:"next_checkpoint"`
}
type PauseInterval struct {
	Reason          string    `json:"reason"`
	Impact          string    `json:"impact"`
	Control         string    `json:"control"`
	PausedAt        time.Time `json:"paused_at"`
	ResumedAt       time.Time `json:"resumed_at"`
	DurationSeconds int64     `json:"duration_seconds"`
	PausedBy        string    `json:"paused_by"`
	ResumedBy       string    `json:"resumed_by"`
}
type RevisionChange struct {
	TargetFrequency, FallbackPath, LeadEngineer string
	PlannedStartAt, PlannedEndAt                time.Time
	ParticipantRoles                            []string
}

func (c *DrillCase) Revise(in RevisionChange, actor, requestID string, at time.Time) error {
	if c.Status != StatusDraft {
		return ErrInvalidState
	}
	if strings.TrimSpace(actor) == "" || strings.TrimSpace(requestID) == "" {
		return rule("required_fields", "操作者和 request_id 不能为空")
	}
	if strings.TrimSpace(in.TargetFrequency) == "" || strings.TrimSpace(in.FallbackPath) == "" || strings.TrimSpace(in.LeadEngineer) == "" || in.PlannedStartAt.IsZero() || len(in.ParticipantRoles) == 0 {
		return rule("required_fields", "修订字段不能为空")
	}
	if !validFrequency(in.TargetFrequency) {
		return rule("frequency_format", "目标频率格式无效")
	}
	if in.PlannedEndAt.IsZero() {
		in.PlannedEndAt = in.PlannedStartAt.Add(time.Hour)
	}
	if !in.PlannedEndAt.After(in.PlannedStartAt) {
		return rule("planned_window", "计划结束时间必须晚于开始时间")
	}
	oldFreq, oldFallback, oldStart, oldEnd, oldLead := c.TargetFrequency, c.FallbackPath, c.PlannedStartAt, c.PlannedEndAt, c.LeadEngineer
	oldRoles := append([]string(nil), c.ParticipantRoles...)
	c.TargetFrequency, c.FallbackPath, c.LeadEngineer = strings.TrimSpace(in.TargetFrequency), strings.TrimSpace(in.FallbackPath), strings.TrimSpace(in.LeadEngineer)
	c.PlannedStartAt, c.PlannedEndAt, c.ParticipantRoles = in.PlannedStartAt.UTC(), in.PlannedEndAt.UTC(), cleanStrings(in.ParticipantRoles)
	invalidated := []string{}
	if oldFreq != c.TargetFrequency {
		invalidated = append(invalidated, "equipment_status")
	}
	if oldFallback != c.FallbackPath {
		invalidated = append(invalidated, "rollback_path")
	}
	if !oldStart.Equal(c.PlannedStartAt) || !oldEnd.Equal(c.PlannedEndAt) {
		invalidated = append(invalidated, "monitoring_validation")
	}
	if oldLead != c.LeadEngineer || strings.Join(oldRoles, "|") != strings.Join(c.ParticipantRoles, "|") {
		invalidated = append(invalidated, "personnel_confirmation")
	}
	if len(invalidated) > 0 {
		for i := range c.PreflightItems {
			for _, cat := range invalidated {
				if c.PreflightItems[i].Category == cat {
					c.PreflightItems[i].Blocking = true
					c.PreflightItems[i].BlockReason = "plan_changed"
				}
			}
		}
	}
	c.emit("case_revised", actor, at, map[string]any{"request_id": requestID, "old_target_frequency": oldFreq, "new_target_frequency": c.TargetFrequency, "old_fallback_path": oldFallback, "new_fallback_path": c.FallbackPath, "old_planned_start": oldStart, "new_planned_start": c.PlannedStartAt, "invalidated_categories": invalidated})
	return nil
}
func validFrequency(v string) bool {
	v = strings.TrimSpace(v)
	_, err := strconv.ParseFloat(strings.TrimSuffix(strings.TrimSuffix(strings.ReplaceAll(v, " ", ""), "MHz"), "kHz"), 64)
	return err == nil && (strings.HasSuffix(v, "MHz") || strings.HasSuffix(v, "kHz"))
}

type BatchPreflightInput struct {
	ID, Category, Requirement, Result, EvidenceRef, CheckedBy string
	CheckedAt                                                 time.Time
}

func (c *DrillCase) RecordPreflightBatch(items []BatchPreflightInput, actor string, at time.Time) error {
	if c.Status != StatusDraft {
		return ErrInvalidState
	}
	if len(items) == 0 {
		return rule("invalid_preflight", "预检批次不能为空")
	}
	seen := map[string]bool{}
	for _, in := range items {
		if seen[in.Category] || !isRequiredCategory(in.Category) {
			return rule("invalid_preflight", "预检分类必须唯一且属于四项清单")
		}
		seen[in.Category] = true
		if strings.TrimSpace(in.EvidenceRef) == "" || strings.TrimSpace(in.CheckedBy) == "" || strings.TrimSpace(in.Requirement) == "" || (in.Result != "pass" && in.Result != "fail") {
			return rule("preflight_evidence_required", "预检项字段无效")
		}
	}
	for _, in := range items {
		if err := c.RecordPreflight(PreflightInput{ID: in.ID, Category: in.Category, Requirement: in.Requirement, Result: PreflightResult(in.Result), EvidenceRef: in.EvidenceRef, CheckedBy: in.CheckedBy, CheckedAt: in.CheckedAt, At: at}); err != nil {
			return err
		}
	}
	c.emit("preflight_batch_recorded", actor, at, map[string]any{"batch_size": len(items), "blocking_count": len(c.PreflightBlockersDetailed())})
	return nil
}

func (c *DrillCase) PauseExecution(in PauseState, actor string, at time.Time) error {
	if c.Status != StatusReady && c.Status != StatusExecuting {
		return ErrInvalidState
	}
	if c.Pause != nil {
		return ErrInvalidState
	}
	if strings.TrimSpace(in.Reason) == "" || strings.TrimSpace(in.Impact) == "" || strings.TrimSpace(in.Control) == "" || strings.TrimSpace(actor) == "" {
		return rule("pause_fields", "暂停原因、影响说明、临时控制和操作者不能为空")
	}
	next := ""
	if len(c.Checkpoints) < len(ExecutionPlan) {
		next = ExecutionPlan[len(c.Checkpoints)].Code
	}
	in.PausedAt = at.UTC()
	in.NextCheckpoint = next
	c.Pause = &in
	c.emit("execution_paused", actor, at, map[string]any{"reason": in.Reason, "next_checkpoint": next})
	return nil
}
func (c *DrillCase) ResumeExecution(reason, evidence, actor string, at time.Time) error {
	if c.Pause == nil {
		return ErrInvalidState
	}
	if strings.TrimSpace(reason) == "" || strings.TrimSpace(evidence) == "" || strings.TrimSpace(actor) == "" {
		return rule("resume_fields", "恢复依据、证据和操作者不能为空")
	}
	if c.HasUncontrolledDeviation() {
		return ErrDeviationBlocked
	}
	p := c.Pause
	dur := at.Sub(p.PausedAt)
	c.PauseHistory = append(c.PauseHistory, PauseInterval{Reason: p.Reason, Impact: p.Impact, Control: p.Control, PausedAt: p.PausedAt, ResumedAt: at.UTC(), DurationSeconds: int64(dur.Seconds()), PausedBy: actor, ResumedBy: actor})
	c.Pause = nil
	c.emit("execution_resumed", actor, at, map[string]any{"evidence_ref": evidence, "duration_seconds": int64(dur.Seconds())})
	return nil
}

type ExtensionRequest struct {
	ID            string     `json:"id"`
	Reason        string     `json:"reason"`
	NewDueAt      time.Time  `json:"new_due_at"`
	Impact        string     `json:"impact"`
	RequestedBy   string     `json:"requested_by"`
	RequestedAt   time.Time  `json:"requested_at"`
	Status        string     `json:"status"`
	DecisionNote  string     `json:"decision_note,omitempty"`
	DecidedBy     string     `json:"decided_by,omitempty"`
	DecidedAt     *time.Time `json:"decided_at,omitempty"`
	OriginalDueAt time.Time  `json:"original_due_at"`
}

func (c *DrillCase) RequestExtension(id, reason, impact, actor string, newDue, at time.Time) error {
	d, ok := c.findDeviation(id)
	if !ok {
		return rule("deviation_not_found", "偏差不存在")
	}
	if d.Status == DeviationClosed {
		return ErrInvalidState
	}
	if d.DueAt == nil {
		return rule("extension_invalid", "偏差尚未设置截止时间")
	}
	if strings.TrimSpace(reason) == "" || strings.TrimSpace(impact) == "" || strings.TrimSpace(actor) == "" || !newDue.After(*d.DueAt) || !newDue.After(at) {
		return rule("extension_invalid", "延期参数无效")
	}
	if d.Extension != nil && d.Extension.Status == "pending" {
		return ErrConflict
	}
	d.Extension = &ExtensionRequest{ID: "ext_" + strconv.FormatInt(at.UnixNano(), 10), Reason: reason, Impact: impact, NewDueAt: newDue.UTC(), RequestedBy: actor, RequestedAt: at.UTC(), Status: "pending", OriginalDueAt: *d.DueAt}
	c.emit("extension_requested", actor, at, map[string]any{"deviation_id": id, "original_due_at": d.Extension.OriginalDueAt, "new_due_at": d.Extension.NewDueAt, "reason": reason, "impact": impact})
	return nil
}
func (c *DrillCase) DecideExtension(id, decision, note, actor string, at time.Time) error {
	d, ok := c.findDeviation(id)
	if !ok || d.Extension == nil {
		return rule("extension_not_found", "延期申请不存在")
	}
	if d.Extension.Status != "pending" {
		return ErrInvalidState
	}
	if !strings.Contains(actor, "技术负责人") {
		return rule("review_role", "仅技术负责人可以审批延期")
	}
	if decision != "approve" && decision != "reject" {
		return rule("decision", "审批决定必须为 approve 或 reject")
	}
	if decision == "reject" && strings.TrimSpace(note) == "" {
		return rule("review_note", "退回时必须填写意见")
	}
	d.Extension.Status = decision
	d.Extension.DecisionNote = note
	d.Extension.DecidedBy = actor
	d.Extension.DecidedAt = timePtr(at.UTC())
	if decision == "approve" {
		d.DueAt = timePtr(d.Extension.NewDueAt)
	}
	c.emit("extension_"+decision, actor, at, map[string]any{"deviation_id": id, "note": note, "new_due_at": d.Extension.NewDueAt})
	return nil
}

func (c *DrillCase) DynamicPreflightBlockers(now time.Time) map[string]string {
	out := map[string]string{}
	for _, cat := range RequiredPreflightCategories {
		out[cat] = "missing"
	}
	for _, i := range c.PreflightItems {
		if i.Result != PreflightPass {
			out[i.Category] = "failed"
			continue
		}
		if i.Blocking {
			out[i.Category] = i.BlockReason
			continue
		}
		if i.CheckedAt.Before(now.Add(-24 * time.Hour)) {
			out[i.Category] = "evidence_expired"
		} else {
			delete(out, i.Category)
		}
	}
	return out
}
