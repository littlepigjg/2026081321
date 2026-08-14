package model

import "time"

type TransformOperation string

const (
	OpUppercase  TransformOperation = "uppercase"
	OpLowercase  TransformOperation = "lowercase"
	OpReverse    TransformOperation = "reverse"
	OpSubstring  TransformOperation = "substring"
	OpTrim       TransformOperation = "trim"
)

func (op TransformOperation) Valid() bool {
	switch op {
	case OpUppercase, OpLowercase, OpReverse, OpSubstring, OpTrim:
		return true
	default:
		return false
	}
}

type TransformRequest struct {
	Text      string             `json:"text"`
	Operation TransformOperation `json:"operation"`
	Start     int                `json:"start,omitempty"`
	End       int                `json:"end,omitempty"`
}

type TransformResponse struct {
	Result      string    `json:"result"`
	Original    string    `json:"original"`
	Operation   string    `json:"operation"`
	ProcessedAt time.Time `json:"processed_at"`
}

type StatsRequest struct {
	Text  string `json:"text"`
	TopN  int    `json:"top_n"`
}

type WordFrequency struct {
	Word  string `json:"word"`
	Count int    `json:"count"`
}

type StatsResponse struct {
	Frequencies []WordFrequency `json:"frequencies"`
	TotalWords  int             `json:"total_words"`
	UniqueWords int             `json:"unique_words"`
}

type ValidateType string

const (
	ValidateEmail       ValidateType = "email"
	ValidatePhone       ValidateType = "phone"
	ValidateURL         ValidateType = "url"
	ValidateCreditCard  ValidateType = "credit_card"
)

func (vt ValidateType) Valid() bool {
	switch vt {
	case ValidateEmail, ValidatePhone, ValidateURL, ValidateCreditCard:
		return true
	default:
		return false
	}
}

type ValidateRequest struct {
	Text string       `json:"text"`
	Type ValidateType `json:"type"`
}

type ValidateResponse struct {
	Valid bool   `json:"valid"`
	Type  string `json:"type"`
}

type HistoryRecord struct {
	ID            int       `json:"id"`
	Endpoint      string    `json:"endpoint"`
	Operation     string    `json:"operation"`
	InputLength   int       `json:"input_length"`
	OutputLength  int       `json:"output_length"`
	DurationMs    int64     `json:"duration_ms"`
	Success       bool      `json:"success"`
	ErrorMessage  string    `json:"error_message,omitempty"`
	Timestamp     time.Time `json:"timestamp"`
	ClientAddr    string    `json:"client_addr"`
}

type HistoryResponse struct {
	Records []HistoryRecord `json:"records"`
	Total   int             `json:"total"`
	Limit   int             `json:"limit"`
	Offset  int             `json:"offset"`
}

type OperationStats struct {
	Count        int64 `json:"count"`
	TotalMs      int64 `json:"total_ms"`
	AvgMs        int64 `json:"avg_ms"`
	MinMs        int64 `json:"min_ms"`
	MaxMs        int64 `json:"max_ms"`
	ErrorCount   int64 `json:"error_count"`
}

type GlobalStatsResponse struct {
	Operations     map[string]*OperationStats `json:"operations"`
	TotalRequests  int64                     `json:"total_requests"`
	TotalErrors    int64                     `json:"total_errors"`
	UptimeSeconds  int64                     `json:"uptime_seconds"`
	StartedAt      time.Time                 `json:"started_at"`
	LastBackground time.Time                 `json:"last_background"`
	AvgLastMinute  map[string]int64          `json:"avg_last_minute"`
}

type ErrorResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Detail  string `json:"detail,omitempty"`
}

func NewErrorResponse(code int, msg, detail string) ErrorResponse {
	return ErrorResponse{
		Code:    code,
		Message: msg,
		Detail:  detail,
	}
}

type SnapshotData struct {
	Records    []HistoryRecord       `json:"records"`
	TotalCount int64                 `json:"total_count"`
	Timestamp  time.Time             `json:"timestamp"`
	Stats      map[string]*OperationStats `json:"stats"`
}

type TextProcessor interface {
	Transform(req TransformRequest) (*TransformResponse, error)
	CountWords(text string, topN int) (*StatsResponse, error)
	Validate(text string, vType ValidateType) (*ValidateResponse, error)
}

type HistoryStore interface {
	AddRecord(record HistoryRecord)
	GetRecords(limit, offset int) ([]HistoryRecord, int)
	GetGlobalStats() *GlobalStatsResponse
	SaveSnapshot(path string) error
	LoadSnapshot(path string) error
}