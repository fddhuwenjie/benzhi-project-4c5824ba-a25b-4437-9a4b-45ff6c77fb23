package domain

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

type RerunResult struct {
	ID             string            `json:"id"`
	CheckpointCode string            `json:"checkpoint_code"`
	MeasuredValue  string            `json:"measured_value"`
	Unit           string            `json:"unit,omitempty"`
	EvidenceRef    string            `json:"evidence_ref"`
	Outcome        CheckpointOutcome `json:"outcome"`
	RecordedBy     string            `json:"recorded_by"`
	RecordedAt     time.Time         `json:"recorded_at"`
}

type Deviation struct {
	ID                 string                   `json:"id"`
	DrillCaseID        string                   `json:"drill_case_id"`
	CheckpointID       string                   `json:"checkpoint_id"`
	Severity           string                   `json:"severity"`
	Impact             string                   `json:"impact"`
	Containment        string                   `json:"containment"`
	Owner              string                   `json:"owner"`
	DueAt              *time.Time               `json:"due_at,omitempty"`
	TargetCheckpoints  []string                 `json:"target_checkpoints"`
	RerunCriteria      string                   `json:"rerun_criteria"`
	PlanVersion        int                      `json:"plan_version"`
	Status             DeviationStatus          `json:"status"`
	PlanReviewNote     string                   `json:"plan_review_note,omitempty"`
	ApprovedBy         string                   `json:"approved_by,omitempty"`
	ApprovedAt         *time.Time               `json:"approved_at,omitempty"`
	RerunResults       []RerunResult            `json:"rerun_results"`
	ClosedAt           *time.Time               `json:"closed_at,omitempty"`
	ClosureEvidenceRef string                   `json:"closure_evidence_ref,omitempty"`
	Extension          *ExtensionRequest        `json:"extension,omitempty"`
	Standards          map[string]RerunStandard `json:"standards,omitempty"`
}

type RerunStandard struct {
	Metric      string  `json:"metric"`
	Operator    string  `json:"operator"`
	Threshold   float64 `json:"threshold"`
	Unit        string  `json:"unit"`
	Tolerance   float64 `json:"tolerance,omitempty"`
	Description string  `json:"description,omitempty"`
}

type DeviationInput struct {
	ID, CheckpointID, Severity, Impact, Containment, Actor string
	At                                                     time.Time
}

func (c *DrillCase) RegisterDeviation(in DeviationInput) error {
	if err := c.ensureMutable(); err != nil {
		return err
	}
	if c.Status != StatusExecuting && c.Status != StatusReview {
		return ErrInvalidState
	}
	if _, ok := c.FindCheckpoint(in.CheckpointID); !ok {
		return rule("checkpoint_not_found", "偏差关联的检查点不存在")
	}
	if strings.TrimSpace(in.ID) == "" || strings.TrimSpace(in.Impact) == "" || strings.TrimSpace(in.Actor) == "" {
		return rule("deviation_fields", "偏差 ID、影响和登记人均为必填")
	}
	if in.Severity != "low" && in.Severity != "medium" && in.Severity != "high" {
		return rule("severity", "严重度必须为 low、medium 或 high")
	}
	status := DeviationOpen
	if strings.TrimSpace(in.Containment) != "" {
		status = DeviationContained
	}
	d := Deviation{ID: in.ID, DrillCaseID: c.ID, CheckpointID: in.CheckpointID, Severity: in.Severity,
		Impact: strings.TrimSpace(in.Impact), Containment: strings.TrimSpace(in.Containment), Status: status,
		TargetCheckpoints: make([]string, 0), RerunResults: make([]RerunResult, 0), PlanVersion: 0}
	c.Deviations = append(c.Deviations, d)
	c.emit("deviation_registered", in.Actor, in.At, map[string]any{"deviation_id": d.ID, "severity": d.Severity, "controlled": status == DeviationContained})
	if status == DeviationContained {
		c.transition(StatusRemediation, in.Actor, "受控偏差等待整改", in.At)
	}
	return nil
}

func (c *DrillCase) ContainDeviation(id, containment, actor string, at time.Time) error {
	if err := c.ensureMutable(); err != nil {
		return err
	}
	d, ok := c.findDeviation(id)
	if !ok {
		return rule("deviation_not_found", "偏差不存在")
	}
	if d.Status != DeviationOpen {
		return ErrInvalidState
	}
	if strings.TrimSpace(containment) == "" || strings.TrimSpace(actor) == "" {
		return rule("containment_required", "临时控制措施和操作者不能为空")
	}
	d.Containment, d.Status = strings.TrimSpace(containment), DeviationContained
	c.emit("deviation_contained", actor, at, map[string]any{"deviation_id": id})
	c.transition(StatusRemediation, actor, "偏差已受控，进入整改", at)
	return nil
}

type RemediationPlanInput struct {
	DeviationID, Owner, Criteria, Actor string
	DueAt                               time.Time
	TargetCheckpoints                   []string
	At                                  time.Time
	Standards                           map[string]RerunStandard
}

func (c *DrillCase) PlanRemediation(in RemediationPlanInput) error {
	if err := c.ensureMutable(); err != nil {
		return err
	}
	if c.Status != StatusRemediation {
		return ErrInvalidState
	}
	d, ok := c.findDeviation(in.DeviationID)
	if !ok {
		return rule("deviation_not_found", "偏差不存在")
	}
	if d.Status != DeviationContained && d.Status != DeviationPlanned {
		return ErrInvalidState
	}
	if strings.TrimSpace(in.Owner) == "" || strings.TrimSpace(in.Criteria) == "" || in.DueAt.IsZero() || len(in.TargetCheckpoints) == 0 {
		return rule("plan_fields", "责任人、截止时间、目标检查点和通过标准均为必填")
	}
	if !in.DueAt.After(in.At) {
		return rule("plan_due_at", "整改截止时间必须晚于当前时间")
	}
	ownerFound := false
	for _, role := range c.ParticipantRoles {
		if strings.EqualFold(strings.TrimSpace(role), strings.TrimSpace(in.Owner)) {
			ownerFound = true
			break
		}
	}
	if !ownerFound {
		return rule("plan_owner_role", "责任人必须属于参与角色")
	}
	for _, code := range in.TargetCheckpoints {
		if !validCheckpointCode(code) {
			return rule("target_checkpoint", "整改目标检查点无效")
		}
	}
	for code, st := range in.Standards {
		if !validCheckpointCode(code) || st.Metric == "" || (st.Operator != "<=" && st.Operator != ">=" && st.Operator != "=" && st.Operator != "<" && st.Operator != ">") || st.Unit == "" {
			return rule("standard_invalid", "结构化通过标准无效")
		}
		if code == "frequency_stable" && st.Unit != "MHz" && st.Unit != "kHz" {
			return rule("standard_invalid", "频率检查点标准单位必须为 MHz 或 kHz")
		}
	}
	if len(cleanStrings(in.TargetCheckpoints)) != len(in.TargetCheckpoints) {
		return rule("target_checkpoint", "目标检查点必须唯一")
	}
	for _, cp := range c.Checkpoints {
		if cp.ID == d.CheckpointID {
			found := false
			for _, code := range in.TargetCheckpoints {
				if code == cp.CheckpointCode {
					found = true
				}
			}
			if !found {
				return rule("target_checkpoint", "目标检查点必须包含关联异常点")
			}
		}
	}
	d.PlanVersion++
	d.Owner, d.DueAt, d.TargetCheckpoints, d.RerunCriteria, d.Status = strings.TrimSpace(in.Owner), timePtr(in.DueAt.UTC()), cleanStrings(in.TargetCheckpoints), strings.TrimSpace(in.Criteria), DeviationPlanned
	d.Standards = in.Standards
	d.PlanReviewNote = ""
	c.emit("remediation_planned", in.Actor, in.At, map[string]any{"deviation_id": d.ID, "targets": d.TargetCheckpoints})
	return nil
}

func (c *DrillCase) ReviewRemediation(id, decision, note, actor string, at time.Time) error {
	if err := c.ensureMutable(); err != nil {
		return err
	}
	if c.Status != StatusRemediation {
		return ErrInvalidState
	}
	d, ok := c.findDeviation(id)
	if !ok {
		return rule("deviation_not_found", "偏差不存在")
	}
	if d.Status != DeviationPlanned {
		return ErrInvalidState
	}
	if strings.TrimSpace(actor) == "" {
		return rule("actor_required", "审批人不能为空")
	}
	if !strings.Contains(actor, "技术负责人") {
		return rule("review_role", "仅技术负责人可以审批整改方案")
	}
	if decision == "reject" {
		if strings.TrimSpace(note) == "" {
			return rule("review_note", "退回时必须填写意见")
		}
		d.Status, d.PlanReviewNote = DeviationContained, strings.TrimSpace(note)
		c.emit("remediation_rejected", actor, at, map[string]any{"deviation_id": id, "note": note})
		return nil
	}
	if decision != "approve" {
		return rule("decision", "审批决定必须为 approve 或 reject")
	}
	d.Status, d.ApprovedBy, d.ApprovedAt, d.PlanReviewNote = DeviationApproved, strings.TrimSpace(actor), timePtr(at.UTC()), strings.TrimSpace(note)
	c.emit("remediation_approved", actor, at, map[string]any{"deviation_id": id})
	if c.allActiveDeviationsApproved() {
		c.transition(StatusRerun, actor, "整改方案已批准", at)
	}
	return nil
}

type RerunInput struct {
	ID, DeviationID, CheckpointCode, MeasuredValue, Unit, EvidenceRef, Actor string
	Outcome                                                                  CheckpointOutcome
	At                                                                       time.Time
}

func (c *DrillCase) RecordRerun(in RerunInput) error {
	if err := c.ensureMutable(); err != nil {
		return err
	}
	if c.Status != StatusRerun {
		return ErrInvalidState
	}
	d, ok := c.findDeviation(in.DeviationID)
	if !ok {
		return rule("deviation_not_found", "偏差不存在")
	}
	if d.Status != DeviationApproved {
		return ErrInvalidState
	}
	expected := nextRerunTarget(d)
	if expected == "" {
		return rule("rerun_complete", "该偏差的复演检查点已全部记录")
	}
	if in.CheckpointCode != expected {
		return ErrOutOfSequence
	}
	if strings.TrimSpace(in.ID) == "" || strings.TrimSpace(in.MeasuredValue) == "" || strings.TrimSpace(in.EvidenceRef) == "" || strings.TrimSpace(in.Actor) == "" {
		return rule("rerun_fields", "复演读数、证据和操作者均为必填")
	}
	if in.Outcome != OutcomePass && in.Outcome != OutcomeFail {
		return rule("rerun_outcome", "复演判定必须为 pass 或 fail")
	}
	if strings.TrimSpace(in.EvidenceRef) == "" {
		return rule("rerun_evidence", "复演证据不能为空")
	}
	for _, r := range d.RerunResults {
		if r.EvidenceRef == strings.TrimSpace(in.EvidenceRef) {
			return rule("duplicate_evidence", "复演证据引用不能重复")
		}
	}
	if st, ok := d.Standards[in.CheckpointCode]; ok {
		if strings.TrimSpace(in.Unit) == "" || in.Unit != st.Unit {
			return rule("unit_mismatch", "复演读数单位与标准不一致")
		}
		v, err := strconv.ParseFloat(strings.TrimSpace(in.MeasuredValue), 64)
		if err != nil {
			return rule("rerun_reading", "复演读数无法解析")
		}
		pass := false
		t := st.Threshold
		tol := st.Tolerance
		switch st.Operator {
		case "<=":
			pass = v <= t+tol
		case ">=":
			pass = v >= t-tol
		case "<":
			pass = v < t+tol
		case ">":
			pass = v > t-tol
		case "=":
			pass = v >= t-tol && v <= t+tol
		}
		if pass {
			in.Outcome = OutcomePass
		} else {
			in.Outcome = OutcomeFail
		}
	} else if in.Outcome == OutcomePass && d.RerunCriteria != "" {
		if strings.Contains(d.RerunCriteria, "数字") {
			if _, err := strconv.ParseFloat(strings.TrimSpace(in.MeasuredValue), 64); err != nil {
				return rule("rerun_standard", "复演读数不符合通过标准")
			}
		}
		if m := regexp.MustCompile(`(>=|<=|>|<|=)\s*([0-9]+(?:\.[0-9]+)?)`).FindStringSubmatch(d.RerunCriteria); len(m) == 3 {
			v, err := strconv.ParseFloat(strings.TrimSpace(in.MeasuredValue), 64)
			t, _ := strconv.ParseFloat(m[2], 64)
			if err != nil || (m[1] == ">=" && v < t) || (m[1] == ">" && v <= t) || (m[1] == "<=" && v > t) || (m[1] == "<" && v >= t) || (m[1] == "=" && v != t) {
				return rule("rerun_standard", "复演读数不符合通过标准")
			}
		}
	}
	result := RerunResult{ID: in.ID, CheckpointCode: in.CheckpointCode, MeasuredValue: strings.TrimSpace(in.MeasuredValue), Unit: strings.TrimSpace(in.Unit), EvidenceRef: strings.TrimSpace(in.EvidenceRef), Outcome: in.Outcome, RecordedBy: strings.TrimSpace(in.Actor), RecordedAt: in.At.UTC()}
	d.RerunResults = append(d.RerunResults, result)
	c.emit("rerun_recorded", in.Actor, in.At, map[string]any{"deviation_id": d.ID, "checkpoint": in.CheckpointCode, "outcome": in.Outcome, "criteria": d.RerunCriteria})
	if in.Outcome == OutcomeFail {
		return nil
	}
	if rerunTargetsPassed(d) {
		d.Status, d.ClosedAt, d.ClosureEvidenceRef = DeviationClosed, timePtr(in.At.UTC()), combinedEvidence(d.RerunResults)
		c.emit("deviation_closed", in.Actor, in.At, map[string]any{"deviation_id": d.ID, "evidence": d.ClosureEvidenceRef})
		if c.allDeviationsClosed() {
			if len(c.Checkpoints) < len(ExecutionPlan) {
				c.transition(StatusExecuting, in.Actor, "定向复演通过，恢复执行检查点", in.At)
			} else {
				c.transition(StatusReview, in.Actor, "定向复演全部通过", in.At)
			}
		}
	}
	return nil
}

func containsRole(roles []string, role string) bool {
	for _, r := range roles {
		if strings.Contains(r, role) {
			return true
		}
	}
	return false
}

func (c *DrillCase) OverdueDeviationCount(now time.Time) int {
	n := 0
	for _, d := range c.Deviations {
		if d.DueAt != nil && d.DueAt.Before(now) && d.Status != DeviationClosed {
			n++
		}
	}
	return n
}
func (c *DrillCase) HasOverdueDeviation(now time.Time) bool { return c.OverdueDeviationCount(now) > 0 }

func (c *DrillCase) HasUncontrolledDeviation() bool {
	for _, d := range c.Deviations {
		if d.Status == DeviationOpen {
			return true
		}
	}
	for _, cp := range c.Checkpoints {
		if cp.Outcome == OutcomeFail {
			linked := false
			for _, d := range c.Deviations {
				if d.CheckpointID == cp.ID && d.Status != DeviationOpen {
					linked = true
					break
				}
			}
			if !linked {
				return true
			}
		}
	}
	return false
}
func (c *DrillCase) hasOpenDeviation() bool {
	for _, d := range c.Deviations {
		if d.Status != DeviationClosed {
			return true
		}
	}
	return false
}
func (c *DrillCase) allDeviationsClosed() bool { return len(c.Deviations) > 0 && !c.hasOpenDeviation() }
func (c *DrillCase) allActiveDeviationsApproved() bool {
	for _, d := range c.Deviations {
		if d.Status != DeviationClosed && d.Status != DeviationApproved {
			return false
		}
	}
	return true
}
func (c *DrillCase) findDeviation(id string) (*Deviation, bool) {
	for i := range c.Deviations {
		if c.Deviations[i].ID == id {
			return &c.Deviations[i], true
		}
	}
	return nil, false
}
func validCheckpointCode(code string) bool {
	for _, d := range ExecutionPlan {
		if d.Code == code {
			return true
		}
	}
	return false
}
func timePtr(value time.Time) *time.Time { return &value }
func nextRerunTarget(d *Deviation) string {
	for _, target := range d.TargetCheckpoints {
		latest := CheckpointOutcome("")
		for _, r := range d.RerunResults {
			if r.CheckpointCode == target {
				latest = r.Outcome
			}
		}
		if latest != OutcomePass {
			return target
		}
	}
	return ""
}
func rerunTargetsPassed(d *Deviation) bool {
	if len(d.TargetCheckpoints) == 0 {
		return false
	}
	for _, target := range d.TargetCheckpoints {
		latest := CheckpointOutcome("")
		for _, r := range d.RerunResults {
			if r.CheckpointCode == target {
				latest = r.Outcome
			}
		}
		if latest != OutcomePass {
			return false
		}
	}
	return true
}
func combinedEvidence(results []RerunResult) string {
	out := ""
	for i, r := range results {
		if i > 0 {
			out += ","
		}
		out += strconv.Quote(r.EvidenceRef)
	}
	return out
}
