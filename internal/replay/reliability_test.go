package replay

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/sahilkhedkar/darknode/internal/capture"
)

func TestRunnerRejectsOversizedResponses(t *testing.T) {
	oldURL, _ := url.Parse("http://old.test")
	candidateURL, _ := url.Parse("http://candidate.test")
	runner, err := NewRunner(Config{
		OldURL: oldURL, CandidateURL: candidateURL, MaxBodyBytes: 8,
		Transport: transportFunc(func(_ *http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader("123456789"))}, nil
		}),
	})
	if err != nil {
		t.Fatal(err)
	}
	results := runner.Run(context.Background(), []capture.Record{{ID: "large", Method: "GET", Path: "/large"}})
	if results[0].Classification != "replay-error" || !strings.Contains(results[0].Error, "max size") {
		t.Fatalf("expected size error: %#v", results[0])
	}
}

func TestRunnerStopsDispatchAfterCancellation(t *testing.T) {
	oldURL, _ := url.Parse("http://old.test")
	candidateURL, _ := url.Parse("http://candidate.test")
	runner, err := NewRunner(Config{
		OldURL: oldURL, CandidateURL: candidateURL, Concurrency: 2, Timeout: time.Second,
		Transport: transportFunc(func(request *http.Request) (*http.Response, error) {
			<-request.Context().Done()
			return nil, request.Context().Err()
		}),
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	started := time.Now()
	results := runner.Run(ctx, []capture.Record{{ID: "one", Method: "GET", Path: "/one"}, {ID: "two", Method: "GET", Path: "/two"}})
	if time.Since(started) > time.Second || len(results) != 2 {
		t.Fatalf("cancellation did not return promptly: %#v", results)
	}
}

func TestRunnerBoundsConcurrency(t *testing.T) {
	oldURL, _ := url.Parse("http://old.test")
	candidateURL, _ := url.Parse("http://candidate.test")
	var active atomic.Int32
	var maximum atomic.Int32
	runner, err := NewRunner(Config{
		OldURL: oldURL, CandidateURL: candidateURL, Concurrency: 2,
		Transport: transportFunc(func(_ *http.Request) (*http.Response, error) {
			current := active.Add(1)
			for {
				previous := maximum.Load()
				if current <= previous || maximum.CompareAndSwap(previous, current) {
					break
				}
			}
			time.Sleep(time.Millisecond)
			active.Add(-1)
			return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(`{"ok":true}`))}, nil
		}),
	})
	if err != nil {
		t.Fatal(err)
	}
	records := make([]capture.Record, 8)
	for i := range records {
		records[i] = capture.Record{ID: string(rune(i + 100)), Method: "GET", Path: "/health"}
	}
	results := runner.Run(context.Background(), records)
	if maximum.Load() > 2 {
		t.Fatalf("concurrency exceeded limit: %d", maximum.Load())
	}
	for _, result := range results {
		if result.Classification != "same" {
			t.Fatalf("unexpected result: %#v", result)
		}
	}
}
