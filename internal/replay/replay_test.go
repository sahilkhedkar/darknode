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

type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return f(request)
}

func TestRunnerReplaysAgainstOldAndCandidate(t *testing.T) {
	oldURL, _ := url.Parse("http://old.test")
	candidateURL, _ := url.Parse("http://candidate.test")
	runner, err := NewRunner(Config{
		OldURL:       oldURL,
		CandidateURL: candidateURL,
		Concurrency:  2,
		Timeout:      time.Second,
		Transport: transportFunc(func(request *http.Request) (*http.Response, error) {
			body := `{"status":"ok"}`
			if request.URL.Host == "candidate.test" {
				body = `{"status":"changed"}`
			}
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body)), Header: http.Header{}}, nil
		}),
	})
	if err != nil {
		t.Fatal(err)
	}
	results := runner.Run(context.Background(), []capture.Record{{ID: "one", Method: "GET", Path: "/health"}})
	if len(results) != 1 || results[0].Classification != "different" {
		t.Fatalf("unexpected replay results: %#v", results)
	}
	if results[0].OldStatus != http.StatusOK || results[0].CandidateStatus != http.StatusOK {
		t.Fatalf("status was not captured: %#v", results[0])
	}
}

func TestRunnerRejectsNonGETAndTimesOut(t *testing.T) {
	oldURL, _ := url.Parse("http://old.test")
	candidateURL, _ := url.Parse("http://candidate.test")
	runner, err := NewRunner(Config{
		OldURL:       oldURL,
		CandidateURL: candidateURL,
		Timeout:      5 * time.Millisecond,
		Transport: transportFunc(func(request *http.Request) (*http.Response, error) {
			<-request.Context().Done()
			return nil, request.Context().Err()
		}),
	})
	if err != nil {
		t.Fatal(err)
	}
	results := runner.Run(context.Background(), []capture.Record{{ID: "post", Method: "POST", Path: "/users"}, {ID: "slow", Method: "GET", Path: "/slow"}})
	if results[0].Classification != "replay-error" || results[1].Classification != "replay-error" {
		t.Fatalf("expected replay errors: %#v", results)
	}
}

func TestRunnerFiltersBaselineNoiseButKeepsCandidateRegression(t *testing.T) {
	oldURL, _ := url.Parse("http://old.test")
	candidateURL, _ := url.Parse("http://candidate.test")
	var oldCalls atomic.Int32
	runner, err := NewRunner(Config{
		OldURL:       oldURL,
		CandidateURL: candidateURL,
		Timeout:      time.Second,
		Transport: transportFunc(func(request *http.Request) (*http.Response, error) {
			body := `{"id":2,"now":"candidate","stable":"same"}`
			if request.URL.Path == "/clock" {
				body = `{"id":1,"now":"candidate","stable":"same"}`
			}
			if request.URL.Host == "old.test" {
				body = `{"id":1,"now":"a","stable":"same"}`
				if request.URL.Path != "/clock" {
					body = `{"id":1,"now":"a","stable":"same"}`
				}
				if oldCalls.Add(1) == 1 {
					body = `{"id":1,"now":"a","stable":"same"}`
				} else {
					body = `{"id":1,"now":"b","stable":"same"}`
				}
			}
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body)), Header: http.Header{}}, nil
		}),
	})
	if err != nil {
		t.Fatal(err)
	}
	results := runner.RunWithNoise(context.Background(), []capture.Record{{ID: "noise", Method: "GET", Path: "/clock"}}, 0)
	if len(results) != 1 || results[0].Classification != "same" {
		t.Fatalf("noise was not filtered: %#v", results)
	}
	if len(results[0].NoisePaths) != 1 || results[0].NoisePaths[0] != "$.now" {
		t.Fatalf("unexpected noise paths: %#v", results[0].NoisePaths)
	}

	oldCalls.Store(0)
	results = runner.RunWithNoise(context.Background(), []capture.Record{{ID: "regression", Method: "GET", Path: "/users/1"}}, 0)
	if results[0].Classification != "different" {
		t.Fatalf("candidate regression should remain visible: %#v", results[0])
	}
}
