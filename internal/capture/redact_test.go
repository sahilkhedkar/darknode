package capture

import (
	"strings"
	"testing"
)

func TestRedactRemovesSensitiveValues(t *testing.T) {
	input := "email=ada@example.test phone=+1 555 123 4567 Bearer abc123"
	output := Redact(input)
	if output == input || containsAny(output, "ada@example.test", "abc123") {
		t.Fatalf("sensitive values were not redacted: %q", output)
	}
}

func TestRedactHeadersProtectsSecrets(t *testing.T) {
	output := RedactHeaders(map[string][]string{
		"Authorization": {"Bearer super-secret"},
		"Cookie":        {"session=private"},
		"X-Request-ID":  {"request-123"},
	})
	if output["Authorization"] != "[REDACTED_SECRET]" || output["Cookie"] != "[REDACTED_SECRET]" {
		t.Fatalf("secret headers were not protected: %#v", output)
	}
	if output["X-Request-ID"] != "request-123" {
		t.Fatalf("non-secret header changed unexpectedly: %#v", output)
	}
}

func containsAny(value string, needles ...string) bool {
	for _, needle := range needles {
		if strings.Contains(value, needle) {
			return true
		}
	}
	return false
}
