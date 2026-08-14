package handler

import (
	"net/http"
	"strconv"
	"time"

	"text-processor/internal/model"
	"text-processor/internal/storage"
	"text-processor/pkg/logger"
)

type HistoryHandler struct {
	history *storage.HistoryStore
}

func NewHistoryHandler(hist *storage.HistoryStore) *HistoryHandler {
	return &HistoryHandler{
		history: hist,
	}
}

func (h *HistoryHandler) HandleHistory(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed", "only GET is supported")
		return
	}

	limit, offset := parsePagination(r)

	startTime := time.Now()
	records, total := h.history.GetRecords(limit, offset)
	duration := time.Since(startTime).Milliseconds()

	resp := model.HistoryResponse{
		Records: records,
		Total:   total,
		Limit:   limit,
		Offset:  offset,
	}

	logger.Debug("History query completed: limit=%d, offset=%d, returned=%d, total=%d, duration_ms=%d",
		limit, offset, len(records), total, duration)

	writeJSON(w, http.StatusOK, resp)
}

func (h *HistoryHandler) HandleGlobalStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed", "only GET is supported")
		return
	}

	startTime := time.Now()
	stats := h.history.GetGlobalStats()
	duration := time.Since(startTime).Milliseconds()

	logger.Debug("Global stats query completed: operations=%d, total_requests=%d, duration_ms=%d",
		len(stats.Operations), stats.TotalRequests, duration)

	writeJSON(w, http.StatusOK, stats)
}

func parsePagination(r *http.Request) (limit, offset int) {
	limit = 10
	offset = 0

	if l := r.URL.Query().Get("limit"); l != "" {
		if v, err := strconv.Atoi(l); err == nil && v > 0 {
			limit = v
		}
	}

	if o := r.URL.Query().Get("offset"); o != "" {
		if v, err := strconv.Atoi(o); err == nil && v >= 0 {
			offset = v
		}
	}

	if limit > 100 {
		limit = 100
	}

	return limit, offset
}

type HistoryQueryParams struct {
	Limit  int
	Offset int
	Start  time.Time
	End    time.Time
}

func ParseHistoryQueryParams(r *http.Request) *HistoryQueryParams {
	params := &HistoryQueryParams{
		Limit:  10,
		Offset: 0,
	}

	if l := r.URL.Query().Get("limit"); l != "" {
		if v, err := strconv.Atoi(l); err == nil && v > 0 {
			params.Limit = v
		}
	}

	if o := r.URL.Query().Get("offset"); o != "" {
		if v, err := strconv.Atoi(o); err == nil && v >= 0 {
			params.Offset = v
		}
	}

	if s := r.URL.Query().Get("start"); s != "" {
		if t, err := time.Parse(time.RFC3339, s); err == nil {
			params.Start = t
		}
	}

	if e := r.URL.Query().Get("end"); e != "" {
		if t, err := time.Parse(time.RFC3339, e); err == nil {
			params.End = t
		}
	}

	return params
}

type HistoryHandlerAdvanced struct {
	history *storage.HistoryStore
}

func NewHistoryHandlerAdvanced(hist *storage.HistoryStore) *HistoryHandlerAdvanced {
	return &HistoryHandlerAdvanced{
		history: hist,
	}
}

func (h *HistoryHandlerAdvanced) HandleHistory(w http.ResponseWriter, r *http.Request) {
	params := ParseHistoryQueryParams(r)
	records, total := h.history.GetRecords(params.Limit, params.Offset)

	resp := model.HistoryResponse{
		Records: records,
		Total:   total,
		Limit:   params.Limit,
		Offset:  params.Offset,
	}

	writeJSON(w, http.StatusOK, resp)
}

func (h *HistoryHandlerAdvanced) HandleClearHistory(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost && r.Method != http.MethodDelete {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed", "only POST or DELETE is supported")
		return
	}

	h.history.Clear()
	logger.Info("History cleared successfully")

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "history cleared",
	})
}

func (h *HistoryHandlerAdvanced) HandleSnapshot(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed", "only POST is supported")
		return
	}

	path := r.URL.Query().Get("path")
	if path == "" {
		path = "history_snapshot.json"
	}

	if err := h.history.SaveSnapshot(path); err != nil {
		logger.Error("Failed to save snapshot: %v", err)
		writeError(w, http.StatusInternalServerError, "snapshot failed", err.Error())
		return
	}

	logger.Info("Snapshot saved to %s", path)

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"success":    true,
		"message":    "snapshot saved",
		"path":       path,
		"record_cnt": h.history.GetRecordCount(),
	})
}

func (h *HistoryHandlerAdvanced) HandleLoadSnapshot(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed", "only POST is supported")
		return
	}

	path := r.URL.Query().Get("path")
	if path == "" {
		path = "history_snapshot.json"
	}

	if err := h.history.LoadSnapshot(path); err != nil {
		logger.Error("Failed to load snapshot: %v", err)
		writeError(w, http.StatusInternalServerError, "load snapshot failed", err.Error())
		return
	}

	logger.Info("Snapshot loaded from %s", path)

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"success":    true,
		"message":    "snapshot loaded",
		"path":       path,
		"record_cnt": h.history.GetRecordCount(),
	})
}