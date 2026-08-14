package processor

import (
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"text-processor/internal/model"
)

type TransformProcessor struct {
	maxInputSize  int
	maxOutputSize int
	allowedOps    map[model.TransformOperation]bool
}

func NewTransformProcessor() *TransformProcessor {
	return &TransformProcessor{
		maxInputSize:  100000,
		maxOutputSize: 100000,
		allowedOps: map[model.TransformOperation]bool{
			model.OpUppercase: true,
			model.OpLowercase: true,
			model.OpReverse:   true,
			model.OpSubstring: true,
			model.OpTrim:      true,
		},
	}
}

func (tp *TransformProcessor) Transform(req model.TransformRequest) (*model.TransformResponse, error) {
	if req.Text == "" {
		return nil, fmt.Errorf("text field is required and cannot be empty")
	}
	if len(req.Text) > tp.maxInputSize {
		return nil, fmt.Errorf("text exceeds maximum allowed size of %d bytes", tp.maxInputSize)
	}
	if !req.Operation.Valid() {
		return nil, fmt.Errorf("unsupported operation: %s", req.Operation)
	}

	var result string
	var err error

	switch req.Operation {
	case model.OpUppercase:
		result, err = doUppercase(req.Text)
	case model.OpLowercase:
		result, err = doLowercase(req.Text)
	case model.OpReverse:
		result, err = doReverse(req.Text)
	case model.OpSubstring:
		result, err = doSubstring(req.Text, req.Start, req.End)
	case model.OpTrim:
		result, err = doTrim(req.Text)
	default:
		return nil, fmt.Errorf("unsupported operation: %s", req.Operation)
	}

	if err != nil {
		return nil, err
	}

	if len(result) > tp.maxOutputSize {
		return nil, fmt.Errorf("output exceeds maximum allowed size of %d bytes", tp.maxOutputSize)
	}

	return &model.TransformResponse{
		Result:      result,
		Original:    req.Text,
		Operation:   string(req.Operation),
		ProcessedAt: time.Now(),
	}, nil
}

func doUppercase(text string) (string, error) {
	if text == "" {
		return "", fmt.Errorf("cannot uppercase empty string")
	}
	var result strings.Builder
	result.Grow(len(text))
	for _, r := range text {
		result.WriteRune(unicode.ToUpper(r))
	}
	return result.String(), nil
}

func doLowercase(text string) (string, error) {
	if text == "" {
		return "", fmt.Errorf("cannot lowercase empty string")
	}
	var result strings.Builder
	result.Grow(len(text))
	for _, r := range text {
		result.WriteRune(unicode.ToLower(r))
	}
	return result.String(), nil
}

func doReverse(text string) (string, error) {
	if text == "" {
		return "", fmt.Errorf("cannot reverse empty string")
	}
	runes := []rune(text)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes), nil
}

func doSubstring(text string, start, end int) (string, error) {
	if text == "" {
		return "", fmt.Errorf("cannot substring empty string")
	}
	if start < 0 {
		start = 0
	}
	if end > len(text) {
		end = len(text)
	}
	if start >= end {
		return "", fmt.Errorf("invalid range: start=%d, end=%d", start, end)
	}
	return text[start:end], nil
}

func doTrim(text string) (string, error) {
	if text == "" {
		return "", fmt.Errorf("cannot trim empty string")
	}
	return strings.TrimSpace(text), nil
}

type SafeTransformProcessor struct {
	*TransformProcessor
}

func NewSafeTransformProcessor() *SafeTransformProcessor {
	return &SafeTransformProcessor{
		TransformProcessor: NewTransformProcessor(),
	}
}

func (stp *SafeTransformProcessor) SafeTransform(req model.TransformRequest) (*model.TransformResponse, error) {
	if req.Operation == model.OpSubstring {
		return stp.safeSubstring(req.Text, req.Start, req.End)
	}
	return stp.Transform(req)
}

func (stp *SafeTransformProcessor) safeSubstring(text string, start, end int) (*model.TransformResponse, error) {
	runes := []rune(text)
	runeCount := len(runes)

	if start < 0 {
		start = 0
	}
	if end > runeCount {
		end = runeCount
	}
	if start >= end {
		return nil, fmt.Errorf("invalid range: start=%d, end=%d", start, end)
	}

	result := string(runes[start:end])
	return &model.TransformResponse{
		Result:      result,
		Original:    text,
		Operation:   "substring",
		ProcessedAt: time.Now(),
	}, nil
}

func IsValidUTF8(s string) bool {
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && size == 1 {
			return false
		}
		i += size
	}
	return true
}

func CountRunes(s string) int {
	return utf8.RuneCountInString(s)
}

func (tp *TransformProcessor) ValidateOperation(op model.TransformOperation) bool {
	return tp.allowedOps[op]
}

func (tp *TransformProcessor) ListOperations() []string {
	ops := make([]string, 0, len(tp.allowedOps))
	for op := range tp.allowedOps {
		ops = append(ops, string(op))
	}
	return ops
}

func (tp *TransformProcessor) SetMaxInputSize(size int) {
	tp.maxInputSize = size
}

func (tp *TransformProcessor) SetMaxOutputSize(size int) {
	tp.maxOutputSize = size
}

type TransformResult struct {
	Text   string
	Length int
	Cost   time.Duration
}

func NewTransformResult(text string, cost time.Duration) *TransformResult {
	return &TransformResult{
		Text:   text,
		Length: len(text),
		Cost:   cost,
	}
}

func (tr *TransformResult) IsEmpty() bool {
	return tr.Text == ""
}

func (tr *TransformResult) IsValid() bool {
	return IsValidUTF8(tr.Text)
}

func (tr *TransformResult) Bytes() []byte {
	return []byte(tr.Text)
}