package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"text-processor/internal/model"
	"text-processor/internal/processor"
	"text-processor/internal/storage"
	"text-processor/pkg/logger"
)

type StatsHandler struct {
	processor *processor.StatsProcessor
	history   *storage.HistoryStore
}

func NewStatsHandler(proc *processor.StatsProcessor, hist *storage.HistoryStore) *StatsHandler {
	return &StatsHandler{
		processor: proc,
		history:   hist,
	}
}

func (h *StatsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed", "only POST is supported")
		return
	}

	startTime := time.Now()
	var req model.StatsRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		duration := time.Since(startTime).Milliseconds()
		h.recordHistory(r, "stats", "stats", false, 0, 0, duration, err)
		writeError(w, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}

	if req.Text == "" {
		duration := time.Since(startTime).Milliseconds()
		h.recordHistory(r, "stats", "stats", false, 0, 0, duration, fmt.Errorf("text is required"))
		writeError(w, http.StatusBadRequest, "validation error", "text field is required")
		return
	}

	if req.TopN <= 0 {
		req.TopN = 10
	}

	resp, err := h.processor.CountWords(req.Text, req.TopN)
	duration := time.Since(startTime).Milliseconds()

	if err != nil {
		h.recordHistory(r, "stats", "stats", false, len(req.Text), 0, duration, err)
		logger.Error("Stats processing failed: error=%v", err)
		writeError(w, http.StatusInternalServerError, "stats computation failed", err.Error())
		return
	}

	h.recordHistory(r, "stats", "stats", true, len(req.Text), len(resp.Frequencies), duration, nil)

	writeJSON(w, http.StatusOK, resp)
	logger.Debug("Stats completed: input_len=%d, top_n=%d, unique=%d, duration_ms=%d",
		len(req.Text), req.TopN, resp.UniqueWords, duration)
}

func (h *StatsHandler) recordHistory(r *http.Request, endpoint, operation string, success bool, inputLen, outputLen int, durationMs int64, err error) {
	errMsg := ""
	if err != nil {
		errMsg = err.Error()
	}
	record := model.HistoryRecord{
		Endpoint:     endpoint,
		Operation:    operation,
		InputLength:  inputLen,
		OutputLength: outputLen,
		DurationMs:   durationMs,
		Success:      success,
		ErrorMessage: errMsg,
		Timestamp:    time.Now(),
		ClientAddr:   r.RemoteAddr,
	}
	h.history.AddRecord(record)
}

type StatsRequestValidator struct {
	maxTextSize int
	defaultTopN int
	maxTopN     int
}

func NewStatsRequestValidator() *StatsRequestValidator {
	return &StatsRequestValidator{
		maxTextSize: 100000,
		defaultTopN:  10,
		maxTopN:     100,
	}
}

func (v *StatsRequestValidator) Validate(req *model.StatsRequest) error {
	if req.Text == "" {
		return fmt.Errorf("text field is required")
	}
	if len(req.Text) > v.maxTextSize {
		return fmt.Errorf("text exceeds maximum size of %d bytes", v.maxTextSize)
	}
	if req.TopN < 0 {
		return fmt.Errorf("top_n cannot be negative")
	}
	if req.TopN > v.maxTopN {
		return fmt.Errorf("top_n cannot exceed %d", v.maxTopN)
	}
	return nil
}

func (v *StatsRequestValidator) Normalize(req *model.StatsRequest) {
	if req.TopN <= 0 {
		req.TopN = v.defaultTopN
	}
	if req.TopN > v.maxTopN {
		req.TopN = v.maxTopN
	}
}

type StatsResponseFormatter struct {
	includeTotal  bool
	includeUnique bool
	sortByCount   bool
}

func NewStatsResponseFormatter() *StatsResponseFormatter {
	return &StatsResponseFormatter{
		includeTotal:  true,
		includeUnique: true,
		sortByCount:   true,
	}
}

func (f *StatsResponseFormatter) Format(resp *model.StatsResponse) map[string]interface{} {
	result := make(map[string]interface{})
	result["frequencies"] = resp.Frequencies
	if f.includeTotal {
		result["total_words"] = resp.TotalWords
	}
	if f.includeUnique {
		result["unique_words"] = resp.UniqueWords
	}
	return result
}

type TextStatsHandler struct {
	analyzer *processor.TextAnalyzer
	history  *storage.HistoryStore
}

func NewTextStatsHandler(analyzer *processor.TextAnalyzer, hist *storage.HistoryStore) *TextStatsHandler {
	return &TextStatsHandler{
		analyzer: analyzer,
		history:  hist,
	}
}

func (h *TextStatsHandler) HandleAnalyze(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed", "only POST is supported")
		return
	}

	startTime := time.Now()
	var req struct {
		Text string `json:"text"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}

	analysis := h.analyzer.Analyze(req.Text)
	duration := time.Since(startTime).Milliseconds()

	record := model.HistoryRecord{
		Endpoint:     "analyze",
		Operation:    "analyze",
		InputLength:  len(req.Text),
		OutputLength: len(analysis),
		DurationMs:   duration,
		Success:      true,
		Timestamp:    time.Now(),
		ClientAddr:   r.RemoteAddr,
	}
	h.history.AddRecord(record)

	writeJSON(w, http.StatusOK, analysis)
}