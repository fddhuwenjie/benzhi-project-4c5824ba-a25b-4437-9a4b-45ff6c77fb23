package storage

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"sync"

	"benzhi-project-4c5824ba-a25b-4437-9a4b-45ff6c77fb23/internal/domain"
)

type FileRepository struct {
	layout      layout
	mu          sync.RWMutex
	cases       map[string]*domain.DrillCase
	idempotency map[string]idempotencyRecord
	audit       map[string][]domain.AuditEvent
}

func Open(root string) (*FileRepository, error) {
	l, err := prepareLayout(root)
	if err != nil {
		return nil, err
	}
	r := &FileRepository{layout: l, cases: map[string]*domain.DrillCase{}, idempotency: map[string]idempotencyRecord{}, audit: map[string][]domain.AuditEvent{}}
	if err := r.loadSnapshots(); err != nil {
		return nil, fmt.Errorf("加载快照: %w", err)
	}
	if err := r.loadAuditAndRecover(); err != nil {
		return nil, fmt.Errorf("校验审计日志: %w", err)
	}
	if err := r.loadIdempotency(); err != nil {
		return nil, fmt.Errorf("加载幂等索引: %w", err)
	}
	return r, nil
}

func (r *FileRepository) Create(ctx context.Context, drill *domain.DrillCase, requestID string) (*domain.DrillCase, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if result, ok := r.idempotency[requestID]; ok {
		return cloneCase(result.Response)
	}
	if _, exists := r.cases[drill.ID]; exists {
		return nil, domain.ErrConflict
	}
	working, err := cloneCase(drill)
	if err != nil {
		return nil, err
	}
	working.PendingEvents = append([]domain.Event(nil), drill.PendingEvents...)
	working.Revision = 1
	if err := r.commit(working, requestID); err != nil {
		return nil, err
	}
	return cloneCase(working)
}

func (r *FileRepository) Update(ctx context.Context, id string, expectedRevision int64, requestID string, mutate func(*domain.DrillCase) error) (*domain.DrillCase, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if result, ok := r.idempotency[requestID]; ok {
		if result.CaseID != id {
			return nil, domain.ErrConflict
		}
		return cloneCase(result.Response)
	}
	current, ok := r.cases[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	if current.Revision != expectedRevision {
		return nil, domain.ErrConflict
	}
	working, err := cloneCase(current)
	if err != nil {
		return nil, err
	}
	if err := mutate(working); err != nil {
		return nil, err
	}
	working.Revision++
	if err := working.Validate(); err != nil {
		return nil, err
	}
	if err := r.commit(working, requestID); err != nil {
		return nil, err
	}
	return cloneCase(working)
}

func (r *FileRepository) Get(ctx context.Context, id string) (*domain.DrillCase, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	c, ok := r.cases[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return cloneCase(c)
}

func (r *FileRepository) List(ctx context.Context) ([]*domain.DrillCase, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]*domain.DrillCase, 0, len(r.cases))
	for _, c := range r.cases {
		cloned, err := cloneCase(c)
		if err != nil {
			return nil, err
		}
		result = append(result, cloned)
	}
	return result, nil
}

func (r *FileRepository) Audit(ctx context.Context, id string) ([]domain.AuditEvent, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	if _, ok := r.cases[id]; !ok {
		return nil, domain.ErrNotFound
	}
	return append([]domain.AuditEvent(nil), r.audit[id]...), nil
}

func (r *FileRepository) commit(c *domain.DrillCase, requestID string) error {
	events := c.PullEvents()
	if len(events) == 0 {
		return errors.New("写事务没有产生领域事件")
	}
	stable, err := cloneCase(c)
	if err != nil {
		return err
	}
	records := make([]logRecord, 0, len(events))
	for _, event := range events {
		payload, err := json.Marshal(event.Details)
		if err != nil {
			return err
		}
		audit := domain.AuditEvent{EventID: randomEventID(), DrillCaseID: c.ID, RequestID: requestID, Revision: c.Revision,
			EventType: event.Type, Actor: event.Actor, OccurredAt: event.OccurredAt, PayloadDigest: digestPayload(payload)}
		records = append(records, logRecord{Audit: audit, Payload: payload, Snapshot: stable})
	}
	if err := r.appendRecords(records); err != nil {
		return err
	}
	if err := atomicJSON(filepath.Join(r.layout.snapshots, safeName(c.ID)+".json"), stable); err != nil {
		return err
	}
	idem := idempotencyRecord{RequestID: requestID, CaseID: c.ID, Revision: c.Revision, Response: stable}
	if err := atomicJSON(filepath.Join(r.layout.idempotency, safeName(requestID)+".json"), idem); err != nil {
		return err
	}
	r.cases[c.ID] = stable
	r.idempotency[requestID] = idem
	for _, record := range records {
		r.audit[c.ID] = append(r.audit[c.ID], record.Audit)
	}
	return nil
}

func (r *FileRepository) appendRecords(records []logRecord) error {
	f, err := os.OpenFile(r.layout.audit, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o640)
	if err != nil {
		return err
	}
	encoder := json.NewEncoder(f)
	for _, record := range records {
		if err := encoder.Encode(record); err != nil {
			f.Close()
			return err
		}
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

func randomEventID() string {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		panic(err)
	}
	return "evt_" + hex.EncodeToString(raw[:])
}

func (r *FileRepository) loadSnapshots() error {
	entries, err := os.ReadDir(r.layout.snapshots)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(r.layout.snapshots, entry.Name()))
		if err != nil {
			return err
		}
		var c domain.DrillCase
		if err := json.Unmarshal(raw, &c); err != nil {
			return err
		}
		if err := c.Validate(); err != nil {
			return err
		}
		r.cases[c.ID] = &c
	}
	return nil
}

func (r *FileRepository) loadAuditAndRecover() error {
	f, err := os.Open(r.layout.audit)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer f.Close()
	reader := bufio.NewReader(f)
	lastRevision := map[string]int64{}
	latest := map[string]*domain.DrillCase{}
	for line := 1; ; line++ {
		raw, readErr := reader.ReadBytes('\n')
		if len(raw) > 0 {
			var record logRecord
			if err := json.Unmarshal(raw, &record); err != nil {
				return fmt.Errorf("第 %d 行格式无效: %w", line, err)
			}
			if digestPayload(record.Payload) != record.Audit.PayloadDigest {
				return fmt.Errorf("第 %d 行摘要不匹配", line)
			}
			previous := lastRevision[record.Audit.DrillCaseID]
			if previous != 0 && record.Audit.Revision != previous && record.Audit.Revision != previous+1 {
				return fmt.Errorf("个案 %s 修订不连续", record.Audit.DrillCaseID)
			}
			if previous == 0 && record.Audit.Revision != 1 {
				return fmt.Errorf("个案 %s 首个修订不是 1", record.Audit.DrillCaseID)
			}
			if record.Snapshot == nil || record.Snapshot.ID != record.Audit.DrillCaseID || record.Snapshot.Revision != record.Audit.Revision {
				return fmt.Errorf("第 %d 行提交快照无效", line)
			}
			lastRevision[record.Audit.DrillCaseID] = record.Audit.Revision
			latest[record.Audit.DrillCaseID] = record.Snapshot
			r.audit[record.Audit.DrillCaseID] = append(r.audit[record.Audit.DrillCaseID], record.Audit)
		}
		if errors.Is(readErr, io.EOF) {
			break
		}
		if readErr != nil {
			return readErr
		}
	}
	for id, eventSnapshot := range latest {
		current, ok := r.cases[id]
		if !ok || current.Revision < eventSnapshot.Revision {
			if err := atomicJSON(filepath.Join(r.layout.snapshots, safeName(id)+".json"), eventSnapshot); err != nil {
				return err
			}
			r.cases[id] = eventSnapshot
		} else if current.Revision > eventSnapshot.Revision {
			return fmt.Errorf("个案 %s 快照修订超前于审计日志", id)
		}
	}
	return nil
}

func (r *FileRepository) loadIdempotency() error {
	entries, err := os.ReadDir(r.layout.idempotency)
	if err != nil {
		return err
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(r.layout.idempotency, entry.Name()))
		if err != nil {
			return err
		}
		var record idempotencyRecord
		if err := json.Unmarshal(raw, &record); err != nil {
			return err
		}
		if record.RequestID == "" || record.Response == nil || record.CaseID != record.Response.ID || record.Revision != record.Response.Revision {
			return fmt.Errorf("幂等记录 %s 无效", entry.Name())
		}
		current, ok := r.cases[record.CaseID]
		if !ok {
			return fmt.Errorf("幂等记录 %s 引用的个案不存在", entry.Name())
		}
		latest, err := cloneCase(current)
		if err != nil {
			return fmt.Errorf("刷新幂等记录 %s: %w", entry.Name(), err)
		}
		record.Response = latest
		record.Revision = latest.Revision
		r.idempotency[record.RequestID] = record
	}
	return nil
}
