package domain

import (
	"strings"
	"time"
)

type PreflightItem struct {
	ID          string          `json:"id"`
	DrillCaseID string          `json:"drill_case_id"`
	Category    string          `json:"category"`
	Requirement string          `json:"requirement"`
	Result      PreflightResult `json:"result"`
	EvidenceRef string          `json:"evidence_ref"`
	CheckedBy   string          `json:"checked_by"`
	CheckedAt   time.Time       `json:"checked_at"`
	Blocking    bool            `json:"blocking"`
	BlockReason string          `json:"block_reason,omitempty"`
}

type PreflightInput struct {
	ID, Category, Requirement, EvidenceRef, CheckedBy string
	Result                                            PreflightResult
	At                                                time.Time
	CheckedAt                                         time.Time
}

func (c *DrillCase) RecordPreflight(in PreflightInput) error {
	if err := c.ensureMutable(); err != nil {
		return err
	}
	if c.Status != StatusDraft {
		return ErrInvalidState
	}
	if strings.TrimSpace(in.ID) == "" || !isRequiredCategory(in.Category) {
		return rule("invalid_preflight", "预检项 ID 或分类无效")
	}
	if in.Result != PreflightPass && in.Result != PreflightFail {
		return rule("invalid_preflight", "预检结论必须为 pass 或 fail")
	}
	if strings.TrimSpace(in.Requirement) == "" || strings.TrimSpace(in.EvidenceRef) == "" || strings.TrimSpace(in.CheckedBy) == "" {
		return rule("preflight_evidence_required", "预检要求、证据和检查人均为必填")
	}
	// 证据引用允许本地标识（如 ev-1）及 URI 形式，空值已在上方拒绝。
	if strings.ContainsAny(strings.TrimSpace(in.EvidenceRef), " \t\r\n") {
		return rule("evidence_invalid", "证据引用格式无效")
	}
	checkedAt := in.CheckedAt
	if checkedAt.IsZero() {
		checkedAt = in.At
	}
	if checkedAt.IsZero() {
		checkedAt = time.Now().UTC()
	}
	stale := checkedAt.Before(c.PlannedStartAt.Add(-24*time.Hour)) || checkedAt.After(c.PlannedEndAt.Add(24*time.Hour))
	if stale {
		in.Result = PreflightFail
	}
	item := PreflightItem{ID: in.ID, DrillCaseID: c.ID, Category: in.Category, Requirement: strings.TrimSpace(in.Requirement),
		Result: in.Result, EvidenceRef: strings.TrimSpace(in.EvidenceRef), CheckedBy: strings.TrimSpace(in.CheckedBy),
		CheckedAt: checkedAt.UTC(), Blocking: in.Result != PreflightPass || stale}
	if stale {
		item.BlockReason = "evidence_expired"
	} else if in.Result != PreflightPass {
		item.BlockReason = "failed"
	}
	replaced := false
	for i := range c.PreflightItems {
		if c.PreflightItems[i].Category == in.Category {
			item.ID = c.PreflightItems[i].ID
			c.PreflightItems[i] = item
			replaced = true
			break
		}
	}
	if !replaced {
		c.PreflightItems = append(c.PreflightItems, item)
	}
	c.emit("preflight_recorded", in.CheckedBy, in.At, map[string]any{"category": in.Category, "result": in.Result, "blocking": item.Blocking})
	return nil
}

func isRequiredCategory(category string) bool {
	for _, value := range RequiredPreflightCategories {
		if category == value {
			return true
		}
	}
	return false
}

func (c *DrillCase) PreflightBlockers() []string {
	results := map[string]PreflightResult{}
	for _, item := range c.PreflightItems {
		results[item.Category] = item.Result
	}
	blockers := make([]string, 0)
	for _, category := range RequiredPreflightCategories {
		if results[category] != PreflightPass {
			blockers = append(blockers, category)
		}
	}
	return blockers
}

func (c *DrillCase) PreflightBlockersDetailed() map[string]string {
	out := map[string]string{}
	for _, cat := range RequiredPreflightCategories {
		out[cat] = "missing"
	}
	for _, item := range c.PreflightItems {
		if item.Result == PreflightPass && !item.Blocking {
			delete(out, item.Category)
		} else if item.BlockReason != "" {
			out[item.Category] = item.BlockReason
		} else {
			out[item.Category] = "failed"
		}
	}
	return out
}

func (c *DrillCase) SubmitForExecution(actor string, at time.Time) error {
	if err := c.ensureMutable(); err != nil {
		return err
	}
	if c.Status != StatusDraft {
		return ErrInvalidState
	}
	if len(c.DynamicPreflightBlockers(at)) > 0 {
		return ErrPreflightBlocked
	}
	if strings.TrimSpace(actor) == "" {
		return rule("actor_required", "提交人不能为空")
	}
	c.transition(StatusReady, actor, "启动预检全部通过", at)
	return nil
}
