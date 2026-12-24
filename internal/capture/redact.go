package capture

import (
	"encoding/json"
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

// RedactJSONPaths replaces configured dot-separated JSON paths. A path may use
// '*' to match every element of an object or array at that level.
func RedactJSONPaths(body string, paths []string) string {
	if len(paths) == 0 || !json.Valid([]byte(body)) {
		return body
	}
	var document any
	if err := json.Unmarshal([]byte(body), &document); err != nil {
		return body
	}
	for _, path := range paths {
		parts := strings.Split(strings.TrimPrefix(path, "$."), ".")
		if path == "$" || path == "" {
			document = "[REDACTED_JSON]"
			continue
		}
		redactJSONAtPath(document, parts)
	}
	redacted, err := json.Marshal(document)
	if err != nil {
		return body
	}
	return string(redacted)
}

func redactJSONAtPath(value any, parts []string) {
	if len(parts) == 0 {
		return
	}
	key := parts[0]
	if object, ok := value.(map[string]any); ok {
		if key == "*" {
			for name, child := range object {
				if len(parts) == 1 {
					object[name] = "[REDACTED_JSON]"
				} else {
					redactJSONAtPath(child, parts[1:])
				}
			}
			return
		}
		child, exists := object[key]
		if !exists {
			return
		}
		if len(parts) == 1 {
			object[key] = "[REDACTED_JSON]"
			return
		}
		redactJSONAtPath(child, parts[1:])
		return
	}
	if list, ok := value.([]any); ok && key == "*" {
		for _, child := range list {
			redactJSONAtPath(child, parts[1:])
		}
	}
}
