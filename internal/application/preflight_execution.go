package application

import (
	"context"
	"errors"
	"time"

	"benzhi-project-4c5824ba-a25b-4437-9a4b-45ff6c77fb23/internal/domain"
)

type RecordPreflightCommand struct {
	MutationMeta
	Category    string    `json:"category"`
	Requirement string    `json:"requirement"`
	Result      string    `json:"result"`
	EvidenceRef string    `json:"evidence_ref"`
	CheckedAt   time.Time `json:"checked_at"`
}

func (s *Service) RecordPreflight(ctx context.Context, id string, cmd RecordPreflightCommand) (CaseView, error) {
	if err := cmd.MutationMeta.validate(true); err != nil {
		return CaseView{}, err
	}
	saved, err := s.repository.Update(ctx, id, cmd.ExpectedRevision, cmd.RequestID, func(c *domain.DrillCase) error {
		return c.RecordPreflight(domain.PreflightInput{ID: s.ids.NewID("preflight"), Category: cmd.Category,
			Requirement: cmd.Requirement, Result: domain.PreflightResult(cmd.Result), EvidenceRef: cmd.EvidenceRef,
			CheckedBy: cmd.Actor, CheckedAt: cmd.CheckedAt, At: s.clock.Now()})
	})
	if err != nil {
		if errors.Is(err, domain.ErrConflict) {
			return CaseView{}, errors.New(err.Error())
		}
		return CaseView{}, err
	}
	return makeView(saved), nil
}

type SubmitExecutionCommand struct{ MutationMeta }

func (s *Service) SubmitExecution(ctx context.Context, id string, cmd SubmitExecutionCommand) (CaseView, error) {
	if err := cmd.MutationMeta.validate(true); err != nil {
		return CaseView{}, err
	}
	saved, err := s.repository.Update(ctx, id, cmd.ExpectedRevision, cmd.RequestID, func(c *domain.DrillCase) error {
		return c.SubmitForExecution(cmd.Actor, s.clock.Now())
	})
	if err != nil {
		if errors.Is(err, domain.ErrConflict) {
			return CaseView{}, errors.New(err.Error())
		}
		return CaseView{}, err
	}
	return makeView(saved), nil
}

type RecordCheckpointCommand struct {
	MutationMeta
	Code          string `json:"code"`
	MeasuredValue string `json:"measured_value"`
	Unit          string `json:"unit"`
	Outcome       string `json:"outcome"`
	EvidenceRef   string `json:"evidence_ref"`
}

func (s *Service) RecordCheckpoint(ctx context.Context, id string, cmd RecordCheckpointCommand) (CaseView, error) {
	if err := cmd.MutationMeta.validate(true); err != nil {
		return CaseView{}, err
	}
	saved, err := s.repository.Update(ctx, id, cmd.ExpectedRevision, cmd.RequestID, func(c *domain.DrillCase) error {
		return c.RecordCheckpoint(domain.CheckpointInput{ID: s.ids.NewID("checkpoint"), Code: cmd.Code,
			MeasuredValue: cmd.MeasuredValue, Unit: cmd.Unit, Outcome: domain.CheckpointOutcome(cmd.Outcome),
			EvidenceRef: cmd.EvidenceRef, RecordedBy: cmd.Actor, At: s.clock.Now()})
	})
	if err != nil {
		if errors.Is(err, domain.ErrConflict) {
			return CaseView{}, errors.New(err.Error())
		}
		return CaseView{}, err
	}
	return makeView(saved), nil
}

type CorrectCheckpointCommand struct {
	MutationMeta
	MeasuredValue string `json:"measured_value"`
	Unit          string `json:"unit"`
	EvidenceRef   string `json:"evidence_ref"`
	Reason        string `json:"reason"`
}

func (s *Service) CorrectCheckpoint(ctx context.Context, id, checkpointID string, cmd CorrectCheckpointCommand) (CaseView, error) {
	if err := cmd.MutationMeta.validate(true); err != nil {
		return CaseView{}, err
	}
	saved, err := s.repository.Update(ctx, id, cmd.ExpectedRevision, cmd.RequestID, func(c *domain.DrillCase) error {
		return c.CorrectLastCheckpoint(domain.CheckpointCorrection{CheckpointID: checkpointID, MeasuredValue: cmd.MeasuredValue, Unit: cmd.Unit, EvidenceRef: cmd.EvidenceRef, Reason: cmd.Reason, Actor: cmd.Actor, At: s.clock.Now()})
	})
	if err != nil {
		if errors.Is(err, domain.ErrConflict) {
			return CaseView{}, errors.New(err.Error())
		}
		return CaseView{}, err
	}
	return makeView(saved), nil
}
