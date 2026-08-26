package application

import (
	"benzhi-project-4c5824ba-a25b-4437-9a4b-45ff6c77fb23/internal/domain"
	"context"
	"fmt"
	"time"
)

type ReviseCaseCommand struct {
	MutationMeta
	TargetFrequency  string    `json:"target_frequency"`
	FallbackPath     string    `json:"fallback_path"`
	PlannedStartAt   time.Time `json:"planned_start_at"`
	PlannedEndAt     time.Time `json:"planned_end_at"`
	LeadEngineer     string    `json:"lead_engineer"`
	ParticipantRoles []string  `json:"participant_roles"`
}

func (s *Service) ReviseCase(ctx context.Context, id string, cmd ReviseCaseCommand) (CaseView, error) {
	if err := cmd.MutationMeta.validate(true); err != nil {
		return CaseView{}, err
	}
	current, err := s.repository.Get(ctx, id)
	if err != nil {
		return CaseView{}, err
	}
	existing, err := s.repository.List(ctx)
	if err != nil {
		return CaseView{}, err
	}
	if cmd.PlannedEndAt.IsZero() {
		cmd.PlannedEndAt = cmd.PlannedStartAt.Add(time.Hour)
	}
	for _, old := range existing {
		if old.ID == id || old.SiteCode != current.SiteCode || old.Status == domain.StatusArchived {
			continue
		}
		if cmd.PlannedStartAt.Before(old.PlannedEndAt) && cmd.PlannedEndAt.After(old.PlannedStartAt) {
			return CaseView{}, &domain.RuleError{Code: "schedule_conflict", Message: fmt.Sprintf("计划窗口与个案 %s 冲突", old.ID)}
		}
	}
	saved, err := s.repository.Update(mutationContext(ctx), id, cmd.ExpectedRevision, cmd.RequestID, func(c *domain.DrillCase) error {
		return c.Revise(domain.RevisionChange{TargetFrequency: cmd.TargetFrequency, FallbackPath: cmd.FallbackPath, PlannedStartAt: cmd.PlannedStartAt, PlannedEndAt: cmd.PlannedEndAt, LeadEngineer: cmd.LeadEngineer, ParticipantRoles: cmd.ParticipantRoles}, cmd.Actor, cmd.RequestID, s.clock.Now())
	})
	if err != nil {
		return CaseView{}, err
	}
	return makeView(saved), nil
}

type BatchPreflightCommand struct {
	MutationMeta
	Items []BatchPreflightItem `json:"items"`
}
type BatchPreflightItem struct {
	ID          string    `json:"id"`
	Category    string    `json:"category"`
	Requirement string    `json:"requirement"`
	Result      string    `json:"result"`
	EvidenceRef string    `json:"evidence_ref"`
	CheckedBy   string    `json:"checked_by"`
	CheckedAt   time.Time `json:"checked_at"`
}

func (s *Service) RecordPreflightBatch(ctx context.Context, id string, cmd BatchPreflightCommand) (CaseView, error) {
	if err := cmd.MutationMeta.validate(true); err != nil {
		return CaseView{}, err
	}
	items := make([]domain.BatchPreflightInput, len(cmd.Items))
	for i, v := range cmd.Items {
		if v.ID == "" {
			v.ID = s.ids.NewID("preflight")
		}
		items[i] = domain.BatchPreflightInput{ID: v.ID, Category: v.Category, Requirement: v.Requirement, Result: v.Result, EvidenceRef: v.EvidenceRef, CheckedBy: v.CheckedBy, CheckedAt: v.CheckedAt}
	}
	saved, err := s.repository.Update(mutationContext(ctx), id, cmd.ExpectedRevision, cmd.RequestID, func(c *domain.DrillCase) error { return c.RecordPreflightBatch(items, cmd.Actor, s.clock.Now()) })
	if err != nil {
		return CaseView{}, err
	}
	return makeView(saved), nil
}

type PauseCommand struct {
	MutationMeta
	Reason  string `json:"reason"`
	Impact  string `json:"impact"`
	Control string `json:"control"`
}

func (s *Service) Pause(ctx context.Context, id string, cmd PauseCommand) (CaseView, error) {
	if err := cmd.MutationMeta.validate(true); err != nil {
		return CaseView{}, err
	}
	saved, err := s.repository.Update(mutationContext(ctx), id, cmd.ExpectedRevision, cmd.RequestID, func(c *domain.DrillCase) error {
		return c.PauseExecution(domain.PauseState{Reason: cmd.Reason, Impact: cmd.Impact, Control: cmd.Control}, cmd.Actor, s.clock.Now())
	})
	if err != nil {
		return CaseView{}, err
	}
	return makeView(saved), nil
}

type ResumeCommand struct {
	MutationMeta
	Reason      string `json:"reason"`
	EvidenceRef string `json:"evidence_ref"`
}

func (s *Service) Resume(ctx context.Context, id string, cmd ResumeCommand) (CaseView, error) {
	if err := cmd.MutationMeta.validate(true); err != nil {
		return CaseView{}, err
	}
	saved, err := s.repository.Update(mutationContext(ctx), id, cmd.ExpectedRevision, cmd.RequestID, func(c *domain.DrillCase) error {
		return c.ResumeExecution(cmd.Reason, cmd.EvidenceRef, cmd.Actor, s.clock.Now())
	})
	if err != nil {
		return CaseView{}, err
	}
	return makeView(saved), nil
}

type ExtensionRequestCommand struct {
	MutationMeta
	Reason   string    `json:"reason"`
	Impact   string    `json:"impact"`
	NewDueAt time.Time `json:"new_due_at"`
}

func (s *Service) RequestExtension(ctx context.Context, id, deviationID string, cmd ExtensionRequestCommand) (CaseView, error) {
	if err := cmd.MutationMeta.validate(true); err != nil {
		return CaseView{}, err
	}
	saved, err := s.repository.Update(mutationContext(ctx), id, cmd.ExpectedRevision, cmd.RequestID, func(c *domain.DrillCase) error {
		return c.RequestExtension(deviationID, cmd.Reason, cmd.Impact, cmd.Actor, cmd.NewDueAt, s.clock.Now())
	})
	if err != nil {
		return CaseView{}, err
	}
	return makeView(saved), nil
}

type ExtensionDecisionCommand struct {
	MutationMeta
	Decision string `json:"decision"`
	Note     string `json:"note"`
}

func (s *Service) DecideExtension(ctx context.Context, id, deviationID string, cmd ExtensionDecisionCommand) (CaseView, error) {
	if err := cmd.MutationMeta.validate(true); err != nil {
		return CaseView{}, err
	}
	saved, err := s.repository.Update(mutationContext(ctx), id, cmd.ExpectedRevision, cmd.RequestID, func(c *domain.DrillCase) error {
		return c.DecideExtension(deviationID, cmd.Decision, cmd.Note, cmd.Actor, s.clock.Now())
	})
	if err != nil {
		return CaseView{}, err
	}
	return makeView(saved), nil
}

func (s *Service) ArchivePackage(ctx context.Context, id string) (*domain.ArchiveSummary, error) {
	return s.ArchiveSummary(ctx, id)
}
