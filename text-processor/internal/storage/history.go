package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"text-processor/internal/model"
)

type HistoryStore struct {
	mu          sync.RWMutex
	records     []model.HistoryRecord
	maxHistory  int
	totalCount  int64
	operation   map[string]*opStats
	startedAt   time.Time
	lastBG      time.Time
}

type opStats struct {
	count      int64
	totalMs    int64
	minMs      int64
	maxMs      int64
	errorCount int64
}

func NewHistoryStore(maxHistory int) *HistoryStore {
	now := time.Now()
	return &HistoryStore{
		records:    make([]model.HistoryRecord, 0, maxHistory),
		maxHistory: maxHistory,
		operation:  make(map[string]*opStats),
		startedAt:  now,
		lastBG:     now,
	}
}

func (h *HistoryStore) AddRecord(record model.HistoryRecord) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.records = append(h.records, record)
	if len(h.records) > h.maxHistory {
		h.records = h.records[len(h.records)-h.maxHistory:]
	}
	atomic.AddInt64(&h.totalCount, 1)

	op := record.Operation
	if op == "" {
		op = "unknown"
	}
	stats, exists := h.operation[op]
	if !exists {
		stats = &opStats{}
		h.operation[op] = stats
	}
	atomic.AddInt64(&stats.count, 1)
	atomic.AddInt64(&stats.totalMs, record.DurationMs)
	if record.DurationMs < stats.minMs || stats.minMs == 0 {
		stats.minMs = record.DurationMs
	}
	if record.DurationMs > stats.maxMs {
		stats.maxMs = record.DurationMs
	}
	if !record.Success {
		atomic.AddInt64(&stats.errorCount, 1)
	}
}

func (h *HistoryStore) GetRecords(limit, offset int) ([]model.HistoryRecord, int) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	total := len(h.records)
	if offset >= total {
		return []model.HistoryRecord{}, total
	}

	end := offset + limit
	if end > total {
		end = total
	}

	result := make([]model.HistoryRecord, end-offset)
	copy(result, h.records[offset:end])
	return result, total
}

func (h *HistoryStore) GetTotal() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.records)
}

func (h *HistoryStore) GetGlobalStats() *model.GlobalStatsResponse {
	h.mu.RLock()
	defer h.mu.RUnlock()

	resp := &model.GlobalStatsResponse{
		Operations:    make(map[string]*model.OperationStats),
		TotalRequests: atomic.LoadInt64(&h.totalCount),
		StartedAt:     h.startedAt,
		LastBackground: h.lastBG,
		UptimeSeconds: int64(time.Since(h.startedAt).Seconds()),
		AvgLastMinute: make(map[string]int64),
	}

	totalErrors := int64(0)
	for op, stats := range h.operation {
		s := &model.OperationStats{
			Count:      atomic.LoadInt64(&stats.count),
			TotalMs:    atomic.LoadInt64(&stats.totalMs),
			MinMs:      stats.minMs,
			MaxMs:      stats.maxMs,
			ErrorCount: atomic.LoadInt64(&stats.errorCount),
		}
		if s.Count > 0 {
			s.AvgMs = s.TotalMs / s.Count
		}
		resp.Operations[op] = s
		totalErrors += s.ErrorCount
		resp.AvgLastMinute[op] = s.AvgMs
	}
	resp.TotalErrors = totalErrors

	return resp
}

func (h *HistoryStore) UpdateBackgroundStats() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.lastBG = time.Now()
}

func (h *HistoryStore) SaveSnapshot(path string) error {
	h.mu.RLock()
	defer h.mu.RUnlock()

	snapshot := model.SnapshotData{
		Records:    make([]model.HistoryRecord, len(h.records)),
		TotalCount: atomic.LoadInt64(&h.totalCount),
		Timestamp:  time.Now(),
		Stats:      make(map[string]*model.OperationStats),
	}
	copy(snapshot.Records, h.records)

	for op, stats := range h.operation {
		s := &model.OperationStats{
			Count:      atomic.LoadInt64(&stats.count),
			TotalMs:    atomic.LoadInt64(&stats.totalMs),
			MinMs:      stats.minMs,
			MaxMs:      stats.maxMs,
			ErrorCount: atomic.LoadInt64(&stats.errorCount),
		}
		if s.Count > 0 {
			s.AvgMs = s.TotalMs / s.Count
		}
		snapshot.Stats[op] = s
	}

	data, err := json.MarshalIndent(snapshot, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal snapshot: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to write snapshot file: %w", err)
	}

	return nil
}

func (h *HistoryStore) LoadSnapshot(path string) error {
	h.mu.Lock()
	defer h.mu.Unlock()

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("failed to read snapshot file: %w", err)
	}

	var snapshot model.SnapshotData
	if err := json.Unmarshal(data, &snapshot); err != nil {
		return fmt.Errorf("failed to unmarshal snapshot: %w", err)
	}

	h.records = snapshot.Records
	h.totalCount = snapshot.TotalCount
	h.operation = make(map[string]*opStats)

	for op, s := range snapshot.Stats {
		stats := &opStats{
			count:      s.Count,
			totalMs:    s.TotalMs,
			minMs:      s.MinMs,
			maxMs:      s.MaxMs,
			errorCount: s.ErrorCount,
		}
		h.operation[op] = stats
	}

	return nil
}

func (h *HistoryStore) Clear() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.records = h.records[:0]
	h.totalCount = 0
	h.operation = make(map[string]*opStats)
}

func (h *HistoryStore) GetOperationNames() []string {
	h.mu.RLock()
	defer h.mu.RUnlock()
	names := make([]string, 0, len(h.operation))
	for op := range h.operation {
		names = append(names, op)
	}
	return names
}

func (h *HistoryStore) GetRecordCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.records)
}