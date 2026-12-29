package replay

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/sahilkhedkar/darknode/internal/capture"
	"github.com/sahilkhedkar/darknode/internal/diff"
)

type Config struct {
	OldURL       *url.URL
	CandidateURL *url.URL
	Concurrency  int
	Timeout      time.Duration
	Transport    http.RoundTripper
	MaxBodyBytes int
}

type Result struct {
	ID                  string            `json:"id"`
	Method              string            `json:"method"`
	Path                string            `json:"path"`
	Query               string            `json:"query,omitempty"`
	OldStatus           int               `json:"old_status"`
	CandidateStatus     int               `json:"candidate_status"`
	OldBody             string            `json:"old_body,omitempty"`
	CandidateBody       string            `json:"candidate_body,omitempty"`
	OldDurationMS       float64           `json:"old_duration_ms"`
	BaselineBStatus     int               `json:"baseline_b_status,omitempty"`
	BaselineBBody       string            `json:"baseline_b_body,omitempty"`
	BaselineBDurationMS float64           `json:"baseline_b_duration_ms,omitempty"`
	CandidateDurationMS float64           `json:"candidate_duration_ms"`
	NoisePaths          []string          `json:"noise_paths,omitempty"`
	Differences         []diff.Difference `json:"differences,omitempty"`
	Classification      string            `json:"classification"`
	Error               string            `json:"error,omitempty"`
}

type Runner struct {
	config Config
}

func NewRunner(config Config) (*Runner, error) {
	if config.OldURL == nil || config.CandidateURL == nil {
		return nil, fmt.Errorf("old and candidate URLs are required")
	}
	if config.Concurrency < 1 {
		config.Concurrency = 1
	}
	if config.Timeout <= 0 {
		config.Timeout = 10 * time.Second
	}
	if config.MaxBodyBytes <= 0 {
		config.MaxBodyBytes = 4 << 20
	}
	return &Runner{config: config}, nil
}

func (r *Runner) Run(ctx context.Context, records []capture.Record) []Result {
	results := make([]Result, len(records))
	if len(records) == 0 {
		return results
	}
	jobs := make(chan int)
	workers := r.config.Concurrency
	if workers > len(records) {
		workers = len(records)
	}
	var wait sync.WaitGroup
	wait.Add(workers)
	for i := 0; i < workers; i++ {
		go func() {
			defer wait.Done()
			for index := range jobs {
				results[index] = r.replayOne(ctx, records[index])
			}
		}()
	}
	for i := range records {
		select {
		case jobs <- i:
		case <-ctx.Done():
			close(jobs)
			wait.Wait()
			return results
		}
	}
	close(jobs)
	wait.Wait()
	return results
}

func (r *Runner) RunWithNoise(ctx context.Context, records []capture.Record, latencyThresholdMS float64) []Result {
	results := make([]Result, len(records))
	if len(records) == 0 {
		return results
	}
	jobs := make(chan int)
	workers := r.config.Concurrency
	if workers > len(records) {
		workers = len(records)
	}
	var wait sync.WaitGroup
	wait.Add(workers)
	for i := 0; i < workers; i++ {
		go func() {
			defer wait.Done()
			for index := range jobs {
				results[index] = r.replayOneWithNoise(ctx, records[index], latencyThresholdMS)
			}
		}()
	}
	for i := range records {
		select {
		case jobs <- i:
		case <-ctx.Done():
			close(jobs)
			wait.Wait()
			return results
		}
	}
	close(jobs)
	wait.Wait()
	return results
}

func (r *Runner) replayOne(parent context.Context, record capture.Record) Result {
	result := Result{ID: record.ID, Method: record.Method, Path: record.Path, Query: record.Query}
	if record.Method != http.MethodGet {
		result.Classification = "replay-error"
		result.Error = "only GET recordings are supported"
		return result
	}
	old, err := r.request(parent, r.config.OldURL, record)
	if err != nil {
		result.Classification = "replay-error"
		result.Error = "old: " + err.Error()
		return result
	}
	candidate, err := r.request(parent, r.config.CandidateURL, record)
	if err != nil {
		result.Classification = "replay-error"
		result.OldStatus = old.status
		result.OldBody = old.body
		result.OldDurationMS = old.durationMS
		result.Error = "candidate: " + err.Error()
		return result
	}
	result.OldStatus, result.CandidateStatus = old.status, candidate.status
	result.OldBody, result.CandidateBody = old.body, candidate.body
	result.OldDurationMS, result.CandidateDurationMS = old.durationMS, candidate.durationMS
	if old.status != candidate.status || old.body != candidate.body {
		result.Classification = "different"
	} else {
		result.Classification = "same"
	}
	return result
}

func (r *Runner) replayOneWithNoise(parent context.Context, record capture.Record, latencyThresholdMS float64) Result {
	result := Result{ID: record.ID, Method: record.Method, Path: record.Path, Query: record.Query}
	if record.Method != http.MethodGet {
		result.Classification = "replay-error"
		result.Error = "only GET recordings are supported"
		return result
	}
	baselineA, err := r.request(parent, r.config.OldURL, record)
	if err != nil {
		result.Classification = "replay-error"
		result.Error = "baseline A: " + err.Error()
		return result
	}
	baselineB, err := r.request(parent, r.config.OldURL, record)
	if err != nil {
		result.Classification = "replay-error"
		result.OldStatus = baselineA.status
		result.OldBody = baselineA.body
		result.OldDurationMS = baselineA.durationMS
		result.Error = "baseline B: " + err.Error()
		return result
	}
	candidate, err := r.request(parent, r.config.CandidateURL, record)
	if err != nil {
		result.Classification = "replay-error"
		result.OldStatus = baselineA.status
		result.OldBody = baselineA.body
		result.OldDurationMS = baselineA.durationMS
		result.BaselineBStatus = baselineB.status
		result.BaselineBBody = baselineB.body
		result.BaselineBDurationMS = baselineB.durationMS
		result.Error = "candidate: " + err.Error()
		return result
	}
	result.OldStatus, result.OldBody, result.OldDurationMS = baselineA.status, baselineA.body, baselineA.durationMS
	result.BaselineBStatus, result.BaselineBBody, result.BaselineBDurationMS = baselineB.status, baselineB.body, baselineB.durationMS
	result.CandidateStatus, result.CandidateBody, result.CandidateDurationMS = candidate.status, candidate.body, candidate.durationMS
	result.NoisePaths = diff.NoisePaths(toSnapshot(baselineA), toSnapshot(baselineB))
	result.Differences = diff.Compare(toSnapshot(baselineA), toSnapshot(candidate), result.NoisePaths, latencyThresholdMS)
	if len(result.Differences) == 0 {
		result.Classification = "same"
	} else {
		result.Classification = "different"
	}
	return result
}

func toSnapshot(value response) diff.Snapshot {
	return diff.Snapshot{Status: value.status, Body: value.body, DurationMS: value.durationMS}
}

type response struct {
	status     int
	body       string
	durationMS float64
}

func (r *Runner) request(parent context.Context, base *url.URL, record capture.Record) (response, error) {
	target := *base
	target.Path = strings.TrimSuffix(base.Path, "/") + "/" + strings.TrimPrefix(record.Path, "/")
	target.RawQuery = record.Query
	ctx, cancel := context.WithTimeout(parent, r.config.Timeout)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, record.Method, target.String(), nil)
	if err != nil {
		return response{}, err
	}
	for key, value := range record.RequestHeaders {
		request.Header.Set(key, value)
	}
	client := &http.Client{Transport: r.config.Transport}
	started := time.Now()
	result, err := client.Do(request)
	if err != nil {
		return response{}, err
	}
	defer result.Body.Close()
	body, err := io.ReadAll(io.LimitReader(result.Body, int64(r.config.MaxBodyBytes)+1))
	if err != nil {
		return response{}, err
	}
	if len(body) > r.config.MaxBodyBytes {
		return response{}, fmt.Errorf("response body exceeds max size of %d bytes", r.config.MaxBodyBytes)
	}
	return response{status: result.StatusCode, body: string(body), durationMS: float64(time.Since(started).Microseconds()) / 1000}, nil
}

func Summary(results []Result) (same, different, errors int) {
	for _, result := range results {
		switch result.Classification {
		case "same":
			same++
		case "different":
			different++
		default:
			errors++
		}
	}
	return
}

func SortResults(results []Result) {
	sort.SliceStable(results, func(i, j int) bool { return results[i].ID < results[j].ID })
}
