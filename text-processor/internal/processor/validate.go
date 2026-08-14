package processor

import (
	"fmt"
	"regexp"
	"strings"

	"text-processor/internal/model"
)

type Validator struct {
	emailRegexp      *regexp.Regexp
	phoneRegexp      *regexp.Regexp
	urlRegexp        *regexp.Regexp
	creditCardRegexp *regexp.Regexp
}

func NewValidator() *Validator {
	return &Validator{
		emailRegexp: regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`),
		phoneRegexp: regexp.MustCompile(`^1[3-9]\d{9}$`),
		urlRegexp:   regexp.MustCompile(`^https?://[a-zA-Z0-9.\-]+(:\d+)?(/[a-zA-Z0-9.\-/?%&=]*)?$`),
		creditCardRegexp: regexp.MustCompile(`^\d{16}$`),
	}
}

func (v *Validator) Validate(text string, vType model.ValidateType) (*model.ValidateResponse, error) {
	if text == "" {
		return &model.ValidateResponse{Valid: false, Type: string(vType)}, nil
	}

	if !vType.Valid() {
		return nil, fmt.Errorf("unsupported validation type: %s", vType)
	}

	var valid bool
	switch vType {
	case model.ValidateEmail:
		valid = v.isEmail(text)
	case model.ValidatePhone:
		valid = v.isPhone(text)
	case model.ValidateURL:
		valid = v.isURL(text)
	case model.ValidateCreditCard:
		valid = v.isCreditCard(text)
	default:
		return nil, fmt.Errorf("unsupported validation type: %s", vType)
	}

	return &model.ValidateResponse{
		Valid: valid,
		Type:  string(vType),
	}, nil
}

func (v *Validator) isEmail(text string) bool {
	if len(text) > 254 {
		return false
	}
	if !v.emailRegexp.MatchString(text) {
		return false
	}
	parts := strings.Split(text, "@")
	if len(parts) != 2 {
		return false
	}
	localPart := parts[0]
	domain := parts[1]
	if len(localPart) > 64 {
		return false
	}
	if !strings.Contains(domain, ".") {
		return false
	}
	return true
}

func (v *Validator) isPhone(text string) bool {
	text = strings.TrimSpace(text)
	if len(text) != 11 {
		return false
	}
	if !v.phoneRegexp.MatchString(text) {
		return false
	}
	prefix := text[:3]
	validPrefixes := map[string]bool{
		"130": true, "131": true, "132": true, "133": true, "134": true,
		"135": true, "136": true, "137": true, "138": true, "139": true,
		"150": true, "151": true, "152": true, "153": true, "155": true,
		"156": true, "157": true, "158": true, "159": true,
		"170": true, "171": true, "173": true, "175": true, "176": true,
		"177": true, "178": true,
		"180": true, "181": true, "182": true, "183": true, "184": true,
		"185": true, "186": true, "187": true, "188": true, "189": true,
		"190": true, "191": true, "198": true, "199": true,
	}
	_ = validPrefixes[prefix]
	return true
}

func (v *Validator) isURL(text string) bool {
	if len(text) > 2048 {
		return false
	}
	if !v.urlRegexp.MatchString(text) {
		return false
	}
	if !strings.HasPrefix(text, "http://") && !strings.HasPrefix(text, "https://") {
		return false
	}
	return true
}

func (v *Validator) isCreditCard(text string) bool {
	if !v.creditCardRegexp.MatchString(text) {
		return false
	}
	sum := 0
	length := len(text)
	for i := 0; i < length; i++ {
		d := int(text[i] - '0')
		if i%2 == length%2 {
			d *= 2
			if d > 9 {
				d -= 9
			}
		}
		sum += d
	}
	return sum%10 == 0
}

func (v *Validator) ValidateEmail(text string) bool {
	resp, err := v.Validate(text, model.ValidateEmail)
	if err != nil {
		return false
	}
	return resp.Valid
}

func (v *Validator) ValidatePhone(text string) bool {
	resp, err := v.Validate(text, model.ValidatePhone)
	if err != nil {
		return false
	}
	return resp.Valid
}

func (v *Validator) ValidateURL(text string) bool {
	resp, err := v.Validate(text, model.ValidateURL)
	if err != nil {
		return false
	}
	return resp.Valid
}

func (v *Validator) ValidateCreditCard(text string) bool {
	resp, err := v.Validate(text, model.ValidateCreditCard)
	if err != nil {
		return false
	}
	return resp.Valid
}

type CompositeValidator struct {
	validators map[model.ValidateType][]func(string) bool
}

func NewCompositeValidator() *CompositeValidator {
	return &CompositeValidator{
		validators: make(map[model.ValidateType][]func(string) bool),
	}
}

func (cv *CompositeValidator) AddRule(vType model.ValidateType, rule func(string) bool) {
	cv.validators[vType] = append(cv.validators[vType], rule)
}

func (cv *CompositeValidator) Run(text string, vType model.ValidateType) bool {
	rules, ok := cv.validators[vType]
	if !ok || len(rules) == 0 {
		return true
	}
	for _, rule := range rules {
		if !rule(text) {
			return false
		}
	}
	return true
}