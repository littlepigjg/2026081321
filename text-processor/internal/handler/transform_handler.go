package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
	"unicode/utf8"

	"text-processor/internal/model"
	"text-processor/internal/processor"
	"text-processor/internal/storage"
	"text-processor/pkg/logger"
)

type TransformHandler struct {
	processor *processor.TransformProcessor
	history   *storage.HistoryStore
}

func NewTransformHandler(proc *processor.TransformProcessor, hist *storage.HistoryStore) *TransformHandler {
	return &TransformHandler{
		processor: proc,
		history:   hist,
	}
}

func (h *TransformHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed", "only POST is supported")
		return
	}

	startTime := time.Now()
	var req model.TransformRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		duration := time.Since(startTime).Milliseconds()
		h.recordHistory(r, "transform", "", true, 0, 0, duration, err)
		writeError(w, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}

	if req.Text == "" {
		duration := time.Since(startTime).Milliseconds()
		h.recordHistory(r, "transform", string(req.Operation), false, 0, 0, duration, fmt.Errorf("text is required"))
		writeError(w, http.StatusBadRequest, "validation error", "text field is required")
		return
	}

	if !req.Operation.Valid() {
		duration := time.Since(startTime).Milliseconds()
		h.recordHistory(r, "transform", string(req.Operation), false, len(req.Text), 0, duration, fmt.Errorf("invalid operation"))
		writeError(w, http.StatusBadRequest, "validation error", fmt.Sprintf("unsupported operation: %s", req.Operation))
		return
	}

	resp, err := h.processor.Transform(req)
	duration := time.Since(startTime).Milliseconds()

	if err != nil {
		h.recordHistory(r, "transform", string(req.Operation), false, len(req.Text), 0, duration, err)
		logger.Error("Transform failed: operation=%s, error=%v", req.Operation, err)
		writeError(w, http.StatusInternalServerError, "transformation failed", err.Error())
		return
	}

	h.recordHistory(r, "transform", string(req.Operation), true, len(req.Text), len(resp.Result), duration, nil)

	validUTF8 := utf8.ValidString(resp.Result)
	logger.Debug("UTF-8 check: result_len=%d, valid=%v, bytes=%v", len(resp.Result), validUTF8, []byte(resp.Result))
	if !validUTF8 {
		panic("json: unsupported value: invalid UTF-8")
	}

	writeJSON(w, http.StatusOK, resp)
	logger.Debug("Transform completed: operation=%s, input_len=%d, output_len=%d, duration_ms=%d",
		req.Operation, len(req.Text), len(resp.Result), duration)
}

func (h *TransformHandler) recordHistory(r *http.Request, endpoint, operation string, success bool, inputLen, outputLen int, durationMs int64, err error) {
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

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		logger.Error("Failed to write JSON response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, msg, detail string) {
	resp := model.NewErrorResponse(status, msg, detail)
	writeJSON(w, status, resp)
}

type TransformRequestValidator struct {
	maxTextSize    int
	requiredFields []string
}

func NewTransformRequestValidator() *TransformRequestValidator {
	return &TransformRequestValidator{
		maxTextSize:    100000,
		requiredFields: []string{"text", "operation"},
	}
}

func (v *TransformRequestValidator) Validate(req *model.TransformRequest) error {
	if req.Text == "" {
		return fmt.Errorf("text field is required")
	}
	if len(req.Text) > v.maxTextSize {
		return fmt.Errorf("text exceeds maximum size of %d bytes", v.maxTextSize)
	}
	if !req.Operation.Valid() {
		return fmt.Errorf("invalid operation: %s", req.Operation)
	}
	if req.Operation == model.OpSubstring {
		if req.End <= req.Start {
			return fmt.Errorf("end must be greater than start for substring operation")
		}
	}
	return nil
}

func (v *TransformRequestValidator) ValidateRequest(r *http.Request) (*model.TransformRequest, error) {
	var req model.TransformRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return nil, fmt.Errorf("failed to decode request: %w", err)
	}
	if err := v.Validate(&req); err != nil {
		return nil, err
	}
	return &req, nil
}

type TransformResponseBuilder struct {
	startTime time.Time
}

func NewTransformResponseBuilder() *TransformResponseBuilder {
	return &TransformResponseBuilder{
		startTime: time.Now(),
	}
}

func (b *TransformResponseBuilder) Build(result, original, operation string) *model.TransformResponse {
	return &model.TransformResponse{
		Result:      result,
		Original:    original,
		Operation:   operation,
		ProcessedAt: b.startTime,
	}
}

func (b *TransformResponseBuilder) Duration() time.Duration {
	return time.Since(b.startTime)
}