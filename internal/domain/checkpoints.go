package domain

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

type ExecutionCheckpoint struct {
	ID             string            `json:"id"`
	DrillCaseID    string            `json:"drill_case_id"`
	CheckpointCode string            `json:"checkpoint_code"`
	Sequence       int               `json:"sequence"`
	Phase          string            `json:"phase"`
	MeasuredValue  string            `json:"measured_value"`
	Unit           string            `json:"unit"`
	Outcome        CheckpointOutcome `json:"outcome"`
	EvidenceRef    string            `json:"evidence_ref"`
	RecordedBy     string            `json:"recorded_by"`
	RecordedAt     time.Time         `json:"recorded_at"`
}

type CheckpointInput struct {
	ID, Code, MeasuredValue, Unit, EvidenceRef, RecordedBy string
	Outcome                                                CheckpointOutcome
	At                                                     time.Time
}

func (c *DrillCase) RecordCheckpoint(in CheckpointInput) error {
	if err := c.ensureMutable(); err != nil {
		return err
	}
	if c.Status != StatusReady && c.Status != StatusExecuting {
		return ErrInvalidState
	}
	if c.Pause != nil {
		return rule("execution_paused", "执行已暂停，恢复后才能记录检查点")
	}
	if c.HasUncontrolledDeviation() {
		return ErrDeviationBlocked
	}
	if len(c.Checkpoints) >= len(ExecutionPlan) {
		return rule("checkpoints_complete", "执行检查点已经全部记录")
	}
	expected := ExecutionPlan[len(c.Checkpoints)]
	if in.Code != expected.Code {
		return ErrOutOfSequence
	}
	if strings.TrimSpace(in.ID) == "" || strings.TrimSpace(in.RecordedBy) == "" || strings.TrimSpace(in.MeasuredValue) == "" || strings.TrimSpace(in.EvidenceRef) == "" {
		return rule("checkpoint_fields", "检查点 ID、操作者、读数和证据均为必填")
	}
	if in.Outcome != OutcomePass && in.Outcome != OutcomeFail {
		return rule("checkpoint_outcome", "检查点判定必须为 pass 或 fail")
	}
	if in.At.Before(c.PlannedStartAt) || in.At.After(c.PlannedEndAt.Add(24*time.Hour)) {
		return rule("checkpoint_time_window", "检查点记录时间不在计划窗口允许范围内")
	}
	unit := strings.TrimSpace(in.Unit)
	if unit == "" && in.Code == "frequency_stable" && strings.Contains(c.TargetFrequency, "MHz") {
		return rule("checkpoint_unit", "频率检查点单位必须为 MHz 或 kHz")
	}
	if in.Code == "frequency_stable" {
		if unit != "MHz" && unit != "kHz" && strings.Contains(c.TargetFrequency, "MHz") {
			return rule("checkpoint_unit", "频率检查点单位必须为 MHz 或 kHz")
		}
		v, err := strconv.ParseFloat(strings.TrimSpace(in.MeasuredValue), 64)
		if err != nil && (strings.Contains(c.TargetFrequency, "MHz") || strings.Contains(c.TargetFrequency, "kHz")) {
			return rule("checkpoint_reading", "频率读数必须为数字")
		}
		targetText := strings.ReplaceAll(strings.TrimSpace(c.TargetFrequency), " ", "")
		target, _ := strconv.ParseFloat(strings.TrimSuffix(strings.TrimSuffix(targetText, "MHz"), "kHz"), 64)
		if err == nil && (strings.HasSuffix(targetText, "MHz") && unit == "MHz" || strings.HasSuffix(targetText, "kHz") && unit == "kHz") && ((v-target) > 0.1 || (v-target) < -0.1) {
			return fmt.Errorf("%w: 读数与目标频率不匹配", ErrInvalid)
		}
	}
	if c.Status == StatusReady {
		c.transition(StatusExecuting, in.RecordedBy, "开始记录执行检查点", in.At)
	}
	cp := ExecutionCheckpoint{ID: in.ID, DrillCaseID: c.ID, CheckpointCode: in.Code, Sequence: expected.Sequence,
		Phase: "execution", MeasuredValue: strings.TrimSpace(in.MeasuredValue), Unit: unit,
		Outcome: in.Outcome, EvidenceRef: strings.TrimSpace(in.EvidenceRef), RecordedBy: strings.TrimSpace(in.RecordedBy), RecordedAt: in.At.UTC()}
	c.Checkpoints = append(c.Checkpoints, cp)
	c.emit("checkpoint_recorded", in.RecordedBy, in.At, map[string]any{"checkpoint_id": cp.ID, "code": cp.CheckpointCode, "outcome": cp.Outcome})
	if len(c.Checkpoints) == len(ExecutionPlan) && in.Outcome == OutcomePass && !c.hasOpenDeviation() {
		c.transition(StatusReview, in.RecordedBy, "执行检查点全部通过且无偏差", in.At)
	}
	return nil
}

type CheckpointCorrection struct {
	CheckpointID, MeasuredValue, Unit, EvidenceRef, Reason, Actor string
	At                                                            time.Time
}

func (c *DrillCase) CorrectLastCheckpoint(in CheckpointCorrection) error {
	if err := c.ensureMutable(); err != nil {
		return err
	}
	if len(c.Checkpoints) == 0 {
		return rule("checkpoint_not_found", "没有可更正的检查点")
	}
	if c.Status != StatusExecuting {
		return ErrInvalidState
	}
	last := &c.Checkpoints[len(c.Checkpoints)-1]
	if last.ID != in.CheckpointID {
		return rule("checkpoint_correction_order", "仅允许更正最后一个检查点")
	}
	if strings.TrimSpace(in.Reason) == "" || strings.TrimSpace(in.MeasuredValue) == "" || strings.TrimSpace(in.EvidenceRef) == "" || strings.TrimSpace(in.Actor) == "" {
		return rule("correction_fields", "更正原因、新读数、证据和操作者均为必填")
	}
	oldValue, oldEvidence := last.MeasuredValue, last.EvidenceRef
	last.MeasuredValue, last.Unit, last.EvidenceRef, last.RecordedBy, last.RecordedAt = strings.TrimSpace(in.MeasuredValue), strings.TrimSpace(in.Unit), strings.TrimSpace(in.EvidenceRef), strings.TrimSpace(in.Actor), in.At.UTC()
	c.emit("checkpoint_corrected", in.Actor, in.At, map[string]any{"checkpoint_id": in.CheckpointID, "old_value": oldValue, "new_value": last.MeasuredValue, "old_evidence": oldEvidence, "new_evidence": last.EvidenceRef, "reason": in.Reason})
	return nil
}

func (c *DrillCase) CheckpointProgress() (completed, total int) {
	return len(c.Checkpoints), len(ExecutionPlan)
}

func (c *DrillCase) FindCheckpoint(id string) (*ExecutionCheckpoint, bool) {
	for i := range c.Checkpoints {
		if c.Checkpoints[i].ID == id {
			return &c.Checkpoints[i], true
		}
	}
	return nil, false
}
