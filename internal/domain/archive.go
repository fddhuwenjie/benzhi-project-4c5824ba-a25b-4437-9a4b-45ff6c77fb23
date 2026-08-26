package domain

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"
	"time"
)

type ArchiveSummary struct {
	CaseID             string                `json:"case_id"`
	SiteCode           string                `json:"site_code"`
	TargetFrequency    string                `json:"target_frequency"`
	FinalConclusion    string                `json:"final_conclusion"`
	SignedBy           string                `json:"signed_by"`
	SignedAt           time.Time             `json:"signed_at"`
	StatusHistory      []StatusTransition    `json:"status_history"`
	PreflightResults   []PreflightItem       `json:"preflight_results"`
	ExecutionResults   []ExecutionCheckpoint `json:"execution_results"`
	DeviationResults   []Deviation           `json:"deviation_results"`
	PreflightPassed    bool                  `json:"preflight_passed"`
	CheckpointProgress string                `json:"checkpoint_progress"`
	DeviationClosed    bool                  `json:"deviation_closed"`
	ContentHash        string                `json:"content_hash"`
	EvidenceIndex      []EvidenceIndexEntry  `json:"evidence_index,omitempty"`
	PauseHistory       []PauseInterval       `json:"pause_history,omitempty"`
	HashValid          bool                  `json:"hash_valid,omitempty"`
}

type EvidenceIndexEntry struct {
	SourceType  string    `json:"source_type"`
	SourceID    string    `json:"source_id"`
	EvidenceRef string    `json:"evidence_ref"`
	RecordedBy  string    `json:"recorded_by"`
	RecordedAt  time.Time `json:"recorded_at"`
}

func (c *DrillCase) ArchiveCase(conclusion, reviewer string, at time.Time) error {
	if err := c.ensureMutable(); err != nil {
		return err
	}
	if c.Status != StatusReview {
		return ErrInvalidState
	}
	if len(c.DynamicPreflightBlockers(at)) != 0 {
		return ErrPreflightBlocked
	}
	if len(c.Checkpoints) != len(ExecutionPlan) {
		return rule("incomplete_checkpoints", "执行检查点尚未全部完成")
	}
	for _, cp := range c.Checkpoints {
		if cp.Outcome != OutcomePass {
			linked := false
			for _, d := range c.Deviations {
				if d.CheckpointID == cp.ID && d.Status == DeviationClosed {
					linked = true
				}
			}
			if !linked {
				return rule("failed_checkpoint", "存在未通过且未完成整改的执行检查点")
			}
		}
	}
	if c.hasOpenDeviation() {
		return rule("open_deviations", "仍有偏差未关闭")
	}
	if c.HasOverdueDeviation(at) {
		return rule("overdue_deviations", "存在逾期整改偏差，禁止封存")
	}
	if strings.TrimSpace(conclusion) == "" || strings.TrimSpace(reviewer) == "" {
		return rule("signature_fields", "最终结论和复核员不能为空")
	}
	completed, total := c.CheckpointProgress()
	summary := &ArchiveSummary{CaseID: c.ID, SiteCode: c.SiteCode, TargetFrequency: c.TargetFrequency,
		FinalConclusion: strings.TrimSpace(conclusion), SignedBy: strings.TrimSpace(reviewer), SignedAt: at.UTC(),
		StatusHistory: append([]StatusTransition(nil), c.StatusHistory...), PreflightResults: append([]PreflightItem(nil), c.PreflightItems...),
		ExecutionResults: append([]ExecutionCheckpoint(nil), c.Checkpoints...), DeviationResults: append([]Deviation(nil), c.Deviations...),
		PreflightPassed: true, CheckpointProgress: progressText(completed, total), DeviationClosed: !c.hasOpenDeviation()}
	summary.PauseHistory = append([]PauseInterval(nil), c.PauseHistory...)
	for _, p := range c.PreflightItems {
		summary.EvidenceIndex = append(summary.EvidenceIndex, EvidenceIndexEntry{SourceType: "preflight", SourceID: p.ID, EvidenceRef: p.EvidenceRef, RecordedBy: p.CheckedBy, RecordedAt: p.CheckedAt})
	}
	for _, cp := range c.Checkpoints {
		summary.EvidenceIndex = append(summary.EvidenceIndex, EvidenceIndexEntry{SourceType: "checkpoint", SourceID: cp.ID, EvidenceRef: cp.EvidenceRef, RecordedBy: cp.RecordedBy, RecordedAt: cp.RecordedAt})
	}
	for _, d := range c.Deviations {
		for _, rr := range d.RerunResults {
			summary.EvidenceIndex = append(summary.EvidenceIndex, EvidenceIndexEntry{SourceType: "rerun", SourceID: rr.ID, EvidenceRef: rr.EvidenceRef, RecordedBy: rr.RecordedBy, RecordedAt: rr.RecordedAt})
		}
	}
	c.Archive, c.ArchivedAt = summary, timePtr(at.UTC())
	c.transition(StatusArchived, reviewer, "复核签署并封存", at)
	summary.StatusHistory = append([]StatusTransition(nil), c.StatusHistory...)
	summary.ContentHash = summaryHash(summary)
	c.emit("case_archived", reviewer, at, map[string]any{"conclusion": summary.FinalConclusion})
	return nil
}

func summaryHash(s *ArchiveSummary) string {
	clone := *s
	clone.ContentHash = ""
	clone.HashValid = false
	raw, _ := json.Marshal(clone)
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}
func (s *ArchiveSummary) VerifyHash() bool {
	return s != nil && s.ContentHash != "" && summaryHash(s) == s.ContentHash
}

func progressText(completed, total int) string {
	return strings.Join([]string{itoa(completed), itoa(total)}, "/")
}

func itoa(value int) string {
	if value == 0 {
		return "0"
	}
	buf := [20]byte{}
	i := len(buf)
	for value > 0 {
		i--
		buf[i] = byte('0' + value%10)
		value /= 10
	}
	return string(buf[i:])
}
