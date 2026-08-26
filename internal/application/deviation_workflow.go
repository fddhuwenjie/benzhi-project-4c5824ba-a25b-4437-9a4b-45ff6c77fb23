package application

import (
	"context"
	"errors"
	"time"

	"benzhi-project-4c5824ba-a25b-4437-9a4b-45ff6c77fb23/internal/domain"
)

type RegisterDeviationCommand struct {
	MutationMeta
	CheckpointID string `json:"checkpoint_id"`
	Severity     string `json:"severity"`
	Impact       string `json:"impact"`
	Containment  string `json:"containment"`
}

func (s *Service) RegisterDeviation(ctx context.Context, id string, cmd RegisterDeviationCommand) (CaseView, error) {
	if err := cmd.MutationMeta.validate(true); err != nil {
		return CaseView{}, err
	}
	saved, err := s.repository.Update(ctx, id, cmd.ExpectedRevision, cmd.RequestID, func(c *domain.DrillCase) error {
		return c.RegisterDeviation(domain.DeviationInput{ID: s.ids.NewID("deviation"), CheckpointID: cmd.CheckpointID,
			Severity: cmd.Severity, Impact: cmd.Impact, Containment: cmd.Containment, Actor: cmd.Actor, At: s.clock.Now()})
	})
	if err != nil {
		if errors.Is(err, domain.ErrConflict) {
			return CaseView{}, errors.New(err.Error())
		}
		return CaseView{}, err
	}
	return makeView(saved), nil
}

type ContainDeviationCommand struct {
	MutationMeta
	Containment string `json:"containment"`
}

func (s *Service) ContainDeviation(ctx context.Context, id, deviationID string, cmd ContainDeviationCommand) (CaseView, error) {
	if err := cmd.MutationMeta.validate(true); err != nil {
		return CaseView{}, err
	}
	saved, err := s.repository.Update(ctx, id, cmd.ExpectedRevision, cmd.RequestID, func(c *domain.DrillCase) error {
		return c.ContainDeviation(deviationID, cmd.Containment, cmd.Actor, s.clock.Now())
	})
	if err != nil {
		if errors.Is(err, domain.ErrConflict) {
			return CaseView{}, errors.New(err.Error())
		}
		return CaseView{}, err
	}
	return makeView(saved), nil
}

type PlanRemediationCommand struct {
	MutationMeta
	Owner             string                          `json:"owner"`
	Criteria          string                          `json:"criteria"`
	DueAt             time.Time                       `json:"due_at"`
	TargetCheckpoints []string                        `json:"target_checkpoints"`
	Standards         map[string]domain.RerunStandard `json:"standards,omitempty"`
}

func (s *Service) PlanRemediation(ctx context.Context, id, deviationID string, cmd PlanRemediationCommand) (CaseView, error) {
	if err := cmd.MutationMeta.validate(true); err != nil {
		return CaseView{}, err
	}
	saved, err := s.repository.Update(ctx, id, cmd.ExpectedRevision, cmd.RequestID, func(c *domain.DrillCase) error {
		return c.PlanRemediation(domain.RemediationPlanInput{DeviationID: deviationID, Owner: cmd.Owner, Criteria: cmd.Criteria,
			DueAt: cmd.DueAt, TargetCheckpoints: cmd.TargetCheckpoints, Standards: cmd.Standards, Actor: cmd.Actor, At: s.clock.Now()})
	})
	if err != nil {
		if errors.Is(err, domain.ErrConflict) {
			return CaseView{}, errors.New(err.Error())
		}
		return CaseView{}, err
	}
	return makeView(saved), nil
}

type ReviewRemediationCommand struct {
	MutationMeta
	Decision string `json:"decision"`
	Note     string `json:"note"`
}

func (s *Service) ReviewRemediation(ctx context.Context, id, deviationID string, cmd ReviewRemediationCommand) (CaseView, error) {
	if err := cmd.MutationMeta.validate(true); err != nil {
		return CaseView{}, err
	}
	saved, err := s.repository.Update(ctx, id, cmd.ExpectedRevision, cmd.RequestID, func(c *domain.DrillCase) error {
		return c.ReviewRemediation(deviationID, cmd.Decision, cmd.Note, cmd.Actor, s.clock.Now())
	})
	if err != nil {
		return CaseView{}, err
	}
	return makeView(saved), nil
}

type RecordRerunCommand struct {
	MutationMeta
	CheckpointCode string `json:"checkpoint_code"`
	MeasuredValue  string `json:"measured_value"`
	Unit           string `json:"unit"`
	Outcome        string `json:"outcome"`
	EvidenceRef    string `json:"evidence_ref"`
}

func (s *Service) RecordRerun(ctx context.Context, id, deviationID string, cmd RecordRerunCommand) (CaseView, error) {
	if err := cmd.MutationMeta.validate(true); err != nil {
		return CaseView{}, err
	}
	saved, err := s.repository.Update(ctx, id, cmd.ExpectedRevision, cmd.RequestID, func(c *domain.DrillCase) error {
		return c.RecordRerun(domain.RerunInput{ID: s.ids.NewID("rerun"), DeviationID: deviationID,
			CheckpointCode: cmd.CheckpointCode, MeasuredValue: cmd.MeasuredValue, Unit: cmd.Unit, Outcome: domain.CheckpointOutcome(cmd.Outcome),
			EvidenceRef: cmd.EvidenceRef, Actor: cmd.Actor, At: s.clock.Now()})
	})
	if err != nil {
		return CaseView{}, err
	}
	return makeView(saved), nil
}

type ArchiveCommand struct {
	MutationMeta
	Conclusion string `json:"conclusion"`
}

func (s *Service) Archive(ctx context.Context, id string, cmd ArchiveCommand) (CaseView, error) {
	if err := cmd.MutationMeta.validate(true); err != nil {
		return CaseView{}, err
	}
	saved, err := s.repository.Update(ctx, id, cmd.ExpectedRevision, cmd.RequestID, func(c *domain.DrillCase) error {
		return c.ArchiveCase(cmd.Conclusion, cmd.Actor, s.clock.Now())
	})
	if err != nil {
		return CaseView{}, err
	}
	return makeView(saved), nil
}
