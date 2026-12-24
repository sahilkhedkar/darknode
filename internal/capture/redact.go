package capture

import (
	"regexp"
	"strings"
)

var (
	emailPattern = regexp.MustCompile(`(?i)[A-Z0-9._%+\-]+@[A-Z0-9.\-]+\.[A-Z]{2,}`)
	phonePattern = regexp.MustCompile(`\b(?:\+?[0-9][0-9 ()-]{7,}[0-9])\b`)
	tokenPattern = regexp.MustCompile(`(?i)(bearer\s+|token[=:]\s*|api[_-]?key[=:]\s*)[^\s,;]+`)
)

func Redact(value string) string {
	value = emailPattern.ReplaceAllString(value, "[REDACTED_EMAIL]")
	value = phonePattern.ReplaceAllString(value, "[REDACTED_PHONE]")
	return tokenPattern.ReplaceAllString(value, "${1}[REDACTED_TOKEN]")
}

func RedactHeaders(headers map[string][]string) map[string]string {
	redacted := make(map[string]string, len(headers))
	for key, values := range headers {
		lower := strings.ToLower(key)
		if lower == "authorization" || lower == "cookie" || strings.Contains(lower, "token") || strings.Contains(lower, "api-key") {
			redacted[key] = "[REDACTED_SECRET]"
			continue
		}
		redacted[key] = Redact(strings.Join(values, ", "))
	}
	return redacted
}
