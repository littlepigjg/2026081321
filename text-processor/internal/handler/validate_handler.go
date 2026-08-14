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

type ValidateHandler struct {
	validator *processor.Validator
	history   *storage.HistoryStore
}

func NewValidateHandler(val *processor.Validator, hist *storage.HistoryStore) *ValidateHandler {
	return &ValidateHandler{
		validator: val,
		history:   hist,
	}
}

func (h *ValidateHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed", "only POST is supported")
		return
	}

	startTime := time.Now()
	var req model.ValidateRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		duration := time.Since(startTime).Milliseconds()
		h.recordHistory(r, "validate", "validate", false, 0, 0, duration, err)
		writeError(w, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}

	if req.Text == "" {
		duration := time.Since(startTime).Milliseconds()
		h.recordHistory(r, "validate", string(req.Type), false, 0, 0, duration, fmt.Errorf("text is required"))
		writeError(w, http.StatusBadRequest, "validation error", "text field is required")
		return
	}

	if !req.Type.Valid() {
		duration := time.Since(startTime).Milliseconds()
		h.recordHistory(r, "validate", string(req.Type), false, len(req.Text), 0, duration, fmt.Errorf("invalid type"))
		writeError(w, http.StatusBadRequest, "validation error", fmt.Sprintf("unsupported validation type: %s", req.Type))
		return
	}

	resp, err := h.validator.Validate(req.Text, req.Type)
	duration := time.Since(startTime).Milliseconds()

	if err != nil {
		h.recordHistory(r, "validate", string(req.Type), false, len(req.Text), 0, duration, err)
		logger.Error("Validation failed: type=%s, error=%v", req.Type, err)
		writeError(w, http.StatusInternalServerError, "validation failed", err.Error())
		return
	}

	h.recordHistory(r, "validate", string(req.Type), true, len(req.Text), 1, duration, nil)

	writeJSON(w, http.StatusOK, resp)
	logger.Debug("Validation completed: type=%s, valid=%v, duration_ms=%d",
		req.Type, resp.Valid, duration)
}

func (h *ValidateHandler) recordHistory(r *http.Request, endpoint, operation string, success bool, inputLen, outputLen int, durationMs int64, err error) {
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

type ValidateRequestValidator struct {
	maxTextSize int
	validTypes  map[model.ValidateType]bool
}

func NewValidateRequestValidator() *ValidateRequestValidator {
	return &ValidateRequestValidator{
		maxTextSize: 2048,
		validTypes: map[model.ValidateType]bool{
			model.ValidateEmail:      true,
			model.ValidatePhone:      true,
			model.ValidateURL:        true,
			model.ValidateCreditCard: true,
		},
	}
}

func (v *ValidateRequestValidator) Validate(req *model.ValidateRequest) error {
	if req.Text == "" {
		return fmt.Errorf("text field is required")
	}
	if len(req.Text) > v.maxTextSize {
		return fmt.Errorf("text exceeds maximum size of %d bytes", v.maxTextSize)
	}
	if !v.validTypes[req.Type] {
		return fmt.Errorf("unsupported validation type: %s", req.Type)
	}
	return nil
}

func (v *ValidateRequestValidator) ValidateRequest(r *http.Request) (*model.ValidateRequest, error) {
	var req model.ValidateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return nil, fmt.Errorf("failed to decode request: %w", err)
	}
	if err := v.Validate(&req); err != nil {
		return nil, err
	}
	return &req, nil
}

type MultiValidatorHandler struct {
	validator *processor.Validator
	history   *storage.HistoryStore
	types     []model.ValidateType
}

func NewMultiValidatorHandler(val *processor.Validator, hist *storage.HistoryStore) *MultiValidatorHandler {
	return &MultiValidatorHandler{
		validator: val,
		history:   hist,
		types: []model.ValidateType{
			model.ValidateEmail,
			model.ValidatePhone,
			model.ValidateURL,
			model.ValidateCreditCard,
		},
	}
}

func (h *MultiValidatorHandler) HandleValidateAll(w http.ResponseWriter, r *http.Request) {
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

	results := make(map[string]bool)
	for _, vType := range h.types {
		resp, err := h.validator.Validate(req.Text, vType)
		if err == nil {
			results[string(vType)] = resp.Valid
		} else {
			results[string(vType)] = false
		}
	}

	duration := time.Since(startTime).Milliseconds()
	record := model.HistoryRecord{
		Endpoint:     "validate_all",
		Operation:    "validate_all",
		InputLength:  len(req.Text),
		OutputLength: len(results),
		DurationMs:   duration,
		Success:      true,
		Timestamp:    time.Now(),
		ClientAddr:   r.RemoteAddr,
	}
	h.history.AddRecord(record)

	writeJSON(w, http.StatusOK, results)
}