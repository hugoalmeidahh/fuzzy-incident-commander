package sanitization

import (
	"regexp"
	"strings"

	"incident-commander/pkg/constants"
)

type Sanitizer struct{}

func NewSanitizer() *Sanitizer {
	return &Sanitizer{}
}

func (s *Sanitizer) SanitizeString(input string) string {
	input = strings.TrimSpace(input)
	input = s.RemoveSQLInjection(input)
	input = s.CleanString(input)
	return input
}

func (s *Sanitizer) SanitizeEmail(email string) string {
	email = strings.ToLower(strings.TrimSpace(email))
	email = s.RemoveSQLInjection(email)
	return email
}

func (s *Sanitizer) SanitizePriority(priority string) string {
	priority = strings.ToLower(strings.TrimSpace(priority))

	for _, p := range constants.ValidPriorities {
		if priority == p {
			return p
		}
	}

	return constants.DefaultPriority
}

func (s *Sanitizer) SanitizeStatus(status string) string {
	status = strings.ToLower(strings.TrimSpace(status))

	for _, s := range constants.ValidStatuses {
		if status == s {
			return s
		}
	}

	return constants.DefaultStatus
}

func (s *Sanitizer) SanitizeRole(role string) string {
	role = strings.ToLower(strings.TrimSpace(role))

	for _, r := range constants.ValidRoles {
		if role == r {
			return r
		}
	}

	return constants.DefaultRole
}

func (s *Sanitizer) SanitizeInt(value int) int {
	if value < 0 {
		return 0
	}
	return value
}

func (s *Sanitizer) SanitizeInt64(value int64) int64 {
	if value < 0 {
		return 0
	}
	return value
}

func (s *Sanitizer) RemoveSQLInjection(input string) string {
	result := input
	for _, keyword := range constants.SQLKeywords {
		re := regexp.MustCompile("(?i)" + regexp.QuoteMeta(keyword))
		result = re.ReplaceAllString(result, "")
	}

	return result
}

func (s *Sanitizer) CleanString(input string) string {
	input = strings.TrimSpace(input)
	spaceRegex := regexp.MustCompile(`\s+`)
	input = spaceRegex.ReplaceAllString(input, " ")

	return input
}
