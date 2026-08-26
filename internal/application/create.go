package application

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"benzhi-project-4c5824ba-a25b-4437-9a4b-45ff6c77fb23/internal/domain"
)

type CreateCaseCommand struct {
	MutationMeta
	SiteCode         string    `json:"site_code"`
	TargetFrequency  string    `json:"target_frequency"`
	FallbackPath     string    `json:"fallback_path"`
	PlannedStartAt   time.Time `json:"planned_start_at"`
	PlannedEndAt     time.Time `json:"planned_end_at"`
	LeadEngineer     string    `json:"lead_engineer"`
	ParticipantRoles []string  `json:"participant_roles"`
}

func (s *Service) CreateCase(ctx context.Context, cmd CreateCaseCommand) (CaseView, error) {
	if err := cmd.MutationMeta.validate(false); err != nil {
		return CaseView{}, err
	}
	if strings.TrimSpace(cmd.LeadEngineer) == "" {
		cmd.LeadEngineer = cmd.Actor
	}
	if !regexp.MustCompile(`^[0-9]{2,3}(?:\.[0-9]{1,3})?\s*(?:MHz|kHz)$`).MatchString(strings.TrimSpace(cmd.TargetFrequency)) {
		return CaseView{}, &domain.RuleError{Code: "frequency_format", Message: "目标频率必须为数字加 MHz 或 kHz，例如 103.7MHz"}
	}
	// 查询同站点计划窗口，冲突时不产生任何写入。
	existing, err := s.repository.List(ctx)
	if err != nil {
		return CaseView{}, err
	}
	start, end := cmd.PlannedStartAt, cmd.PlannedEndAt
	if end.IsZero() {
		end = start.Add(time.Hour)
	}
	for _, old := range existing {
		if old.SiteCode != strings.TrimSpace(cmd.SiteCode) || old.Status == domain.StatusArchived {
			continue
		}
		oldEnd := old.PlannedEndAt
		if oldEnd.IsZero() {
			oldEnd = old.PlannedStartAt.Add(time.Hour)
		}
		if start.Before(oldEnd) && end.After(old.PlannedStartAt) {
			return CaseView{}, &domain.RuleError{Code: "schedule_conflict", Message: fmt.Sprintf("站点 %s 与个案 %s 的计划窗口冲突（%s-%s）", old.SiteCode, old.ID, old.PlannedStartAt.Format(time.RFC3339), oldEnd.Format(time.RFC3339))}
		}
	}
	c, err := domain.NewDrillCase(domain.NewCaseInput{ID: s.ids.NewID("drill"), SiteCode: cmd.SiteCode,
		TargetFrequency: cmd.TargetFrequency, FallbackPath: cmd.FallbackPath, PlannedStartAt: cmd.PlannedStartAt,
		PlannedEndAt: end,
		LeadEngineer: cmd.LeadEngineer, ParticipantRoles: cmd.ParticipantRoles, CreatedAt: s.clock.Now()})
	if err != nil {
		return CaseView{}, err
	}
	saved, err := s.repository.Create(ctx, c, cmd.RequestID)
	if err != nil {
		return CaseView{}, err
	}
	return makeView(saved), nil
}
