package capture

import (
	"io"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestProxyDoesNotPersistSecretsOrOversizedBodies(t *testing.T) {
	target, _ := url.Parse("http://upstream.test")
	store := &memoryStore{}
	recorder := NewRecorder(store, 10)
	defer recorder.Close()
	proxy := NewProxy(target, recorder, Config{
		SampleRate:     1,
		Random:         rand.New(rand.NewSource(1)),
		MaxBodyBytes:   16,
		RedactJSONPath: []string{"profile.phone"},
		Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Set-Cookie": {"session=secret"}},
				Body:       io.NopCloser(strings.NewReader(`{"profile":{"phone":"+1 555 123 4567"},"token":"super-secret"}`)),
			}, nil
		}),
	})
	request := httptest.NewRequest(http.MethodGet, "/?email=ada@example.test&token=super-secret", nil)
	request.Header.Set("Authorization", "Bearer super-secret")
	response := httptest.NewRecorder()
	proxy.ServeHTTP(response, request)
	deadline := time.Now().Add(time.Second)
	for len(store.records) == 0 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if len(store.records) != 1 {
		t.Fatal("expected one record")
	}
	record := store.records[0]
	if !record.BodyTruncated || record.ResponseBody != "[REDACTED_BODY_TOO_LARGE]" {
		t.Fatalf("oversized response was not safely truncated: %#v", record)
	}
	if record.RequestHeaders["Authorization"] != "[REDACTED_SECRET]" || strings.Contains(record.Query, "super-secret") {
		t.Fatalf("request secret reached record: %#v", record)
	}
}
