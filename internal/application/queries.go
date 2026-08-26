package application

import (
	"context"
	"sort"
	"strings"
	"time"

	"benzhi-project-4c5824ba-a25b-4437-9a4b-45ff6c77fb23/internal/domain"
)

func (s *Service) GetCase(ctx context.Context, id string) (CaseView, error) {
	c, err := s.repository.Get(ctx, id)
	if err != nil {
		return CaseView{}, err
	}
	return makeView(c), nil
}

func (s *Service) ListCases(ctx context.Context) ([]CaseView, error) {
	cases, err := s.repository.List(ctx)
	if err != nil {
		return nil, err
	}
	sort.Slice(cases, func(i, j int) bool { return cases[i].CreatedAt.After(cases[j].CreatedAt) })
	views := make([]CaseView, 0, len(cases))
	for _, c := range cases {
		views = append(views, makeView(c))
	}
	return views, nil
}

func (s *Service) AuditTimeline(ctx context.Context, id string) ([]domain.AuditEvent, error) {
	s.auditMu.RLock()
	if cached, ok := s.auditCache[id]; ok {
		result := append([]domain.AuditEvent(nil), cached...)
		s.auditMu.RUnlock()
		return result, nil
	}
	s.auditMu.RUnlock()

	if _, err := s.repository.Get(ctx, id); err != nil {
		return nil, err
	}
	events, err := s.repository.Audit(ctx, id)
	if err != nil {
		return nil, err
	}
	s.auditMu.Lock()
	s.auditCache[id] = append([]domain.AuditEvent(nil), events...)
	s.auditMu.Unlock()
	return events, nil
}

func (s *Service) AuditTimelineFiltered(ctx context.Context, id, eventType, actor string, from, to time.Time, cursor string, limit int) ([]domain.AuditEvent, string, error) {
	events, err := s.AuditTimeline(ctx, id)
	if err != nil {
		return nil, "", err
	}
	start := 0
	if cursor != "" {
		for i, e := range events {
			if e.EventID == cursor {
				start = i + 1
				break
			}
		}
	}
	out := make([]domain.AuditEvent, 0)
	for _, e := range events[start:] {
		if eventType != "" && e.EventType != eventType || actor != "" && !strings.EqualFold(e.Actor, actor) || !from.IsZero() && e.OccurredAt.Before(from) || !to.IsZero() && e.OccurredAt.After(to) {
			continue
		}
		out = append(out, e)
		if limit > 0 && len(out) >= limit {
			break
		}
	}
	next := ""
	if limit > 0 && len(out) == limit {
		next = out[len(out)-1].EventID
	}
	return out, next, nil
}

func (s *Service) ArchiveSummary(ctx context.Context, id string) (*domain.ArchiveSummary, error) {
	c, err := s.repository.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if c.Archive == nil {
		return nil, domain.ErrInvalidState
	}
	c.Archive.HashValid = c.Archive.VerifyHash()
	return c.Archive, nil
}
