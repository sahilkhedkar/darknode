package capture

import (
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

type memoryStore struct {
	records []Record
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return f(request)
}

func (s *memoryStore) Save(record Record) error {
	s.records = append(s.records, record)
	return nil
}

func TestProxyCapturesGETAndDoesNotBlockResponse(t *testing.T) {
	target, _ := url.Parse("http://upstream.test")
	store := &memoryStore{}
	recorder := NewRecorder(store, 10)
	defer recorder.Close()
	proxy := NewProxy(target, recorder, Config{
		SampleRate: 1,
		Random:     rand.New(rand.NewSource(1)),
		Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"X-Request-ID": {"request-123"}},
				Body:       io.NopCloser(strings.NewReader(`{"email":"ada@example.test"}`)),
				Request:    httptest.NewRequest(http.MethodGet, "http://upstream.test/users/1", nil),
			}, nil
		}),
	})

	request := httptest.NewRequest(http.MethodGet, "/users/1?token=private", nil)
	request.Header.Set("Authorization", "Bearer private")
	response := httptest.NewRecorder()
	proxy.ServeHTTP(response, request)

	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), "ada@example.test") {
		t.Fatalf("unexpected proxy response: %d %s", response.Code, response.Body.String())
	}
	deadline := time.Now().Add(time.Second)
	for len(store.records) == 0 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if len(store.records) != 1 {
		t.Fatal("expected one captured record")
	}
	record := store.records[0]
	if strings.Contains(record.ResponseBody, "ada@example.test") || strings.Contains(record.Query, "private") {
		t.Fatalf("record contains unredacted data: %#v", record)
	}
	if record.RequestHeaders["Authorization"] != "[REDACTED_SECRET]" {
		t.Fatalf("authorization was not redacted: %#v", record.RequestHeaders)
	}
}

func TestProxySkipsNonGETRequests(t *testing.T) {
	called := false
	target, _ := url.Parse("http://upstream.test")
	store := &memoryStore{}
	recorder := NewRecorder(store, 10)
	defer recorder.Close()
	proxy := NewProxy(target, recorder, Config{SampleRate: 1, Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
		called = true
		return &http.Response{StatusCode: http.StatusCreated, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(""))}, nil
	})})

	request := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader("body"))
	response := httptest.NewRecorder()
	proxy.ServeHTTP(response, request)
	if !called || len(store.records) != 0 {
		t.Fatalf("POST should be forwarded without being recorded")
	}
}

func TestRecorderCloseFlushesQueuedRecords(t *testing.T) {
	store := &memoryStore{}
	recorder := NewRecorder(store, 2)
	recorder.Submit(Record{ID: "one"})
	recorder.Submit(Record{ID: "two"})
	recorder.Close()
	if len(store.records) != 2 {
		t.Fatalf("expected close to flush records, got %d", len(store.records))
	}
	if recorder.Stats().Persisted != 2 {
		t.Fatalf("expected persisted count to be 2, got %#v", recorder.Stats())
	}
}

func TestRecorderHandlesThousandRecords(t *testing.T) {
	store := &memoryStore{}
	recorder := NewRecorder(store, 1000)
	for i := 0; i < 1000; i++ {
		recorder.Submit(Record{ID: fmt.Sprintf("record-%d", i)})
	}
	recorder.Close()
	if len(store.records) != 1000 {
		t.Fatalf("expected 1000 records, got %d", len(store.records))
	}
}

func BenchmarkProxyCapture(b *testing.B) {
	target, _ := url.Parse("http://upstream.test")
	store := &memoryStore{}
	recorder := NewRecorder(store, b.N+1)
	defer recorder.Close()
	proxy := NewProxy(target, recorder, Config{
		SampleRate: 1,
		Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{},
				Body:       io.NopCloser(strings.NewReader(`{"status":"ok"}`)),
			}, nil
		}),
	})
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		request := httptest.NewRequest(http.MethodGet, "/health", nil)
		response := httptest.NewRecorder()
		proxy.ServeHTTP(response, request)
	}
}
