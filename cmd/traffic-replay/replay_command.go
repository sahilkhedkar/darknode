package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/url"
	"os"
	"time"

	"github.com/sahilkhedkar/darknode/internal/capture"
	"github.com/sahilkhedkar/darknode/internal/replay"
	"github.com/sahilkhedkar/darknode/internal/reporting"
)

func runReplay(args []string) {
	flags := flag.NewFlagSet("replay", flag.ExitOnError)
	recordings := flags.String("recordings", "./recordings", "recording directory")
	oldURL := flags.String("old", "", "old version base URL")
	candidateURL := flags.String("candidate", "", "candidate version base URL")
	output := flags.String("output", "", "optional JSON output file")
	format := flags.String("format", "json", "report format: json, markdown, or text")
	concurrency := flags.Int("concurrency", 4, "maximum concurrent requests")
	timeout := flags.Duration("timeout", 10*time.Second, "per-request timeout")
	latencyThreshold := flags.Float64("latency-threshold-ms", 50, "candidate latency increase required to report a regression")
	maxBodyBytes := flags.Int("max-response-bytes", 4<<20, "maximum response body bytes to compare")
	failOnDifference := flags.Bool("fail-on-difference", false, "exit with status 2 when differences or replay errors are found")
	flags.Parse(args)

	if *oldURL == "" || *candidateURL == "" {
		log.Fatal("replay requires -old and -candidate URLs")
	}
	oldTarget, err := url.Parse(*oldURL)
	if err != nil {
		log.Fatalf("parse old URL: %v", err)
	}
	candidateTarget, err := url.Parse(*candidateURL)
	if err != nil {
		log.Fatalf("parse candidate URL: %v", err)
	}
	store, err := capture.NewFileStore(*recordings)
	if err != nil {
		log.Fatalf("open recordings: %v", err)
	}
	records, err := store.LoadAll()
	if err != nil {
		log.Fatalf("load recordings: %v", err)
	}
	runner, err := replay.NewRunner(replay.Config{
		OldURL:       oldTarget,
		CandidateURL: candidateTarget,
		Concurrency:  *concurrency,
		Timeout:      *timeout,
		MaxBodyBytes: *maxBodyBytes,
	})
	if err != nil {
		log.Fatal(err)
	}
	results := runner.RunWithNoise(context.Background(), records, *latencyThreshold)
	replay.SortResults(results)
	same, different, errors := replay.Summary(results)
	findings := reporting.Group(results)
	resultSet := struct {
		GeneratedAt  time.Time           `json:"generated_at"`
		OldURL       string              `json:"old_url"`
		CandidateURL string              `json:"candidate_url"`
		Total        int                 `json:"total"`
		Same         int                 `json:"same"`
		Different    int                 `json:"different"`
		Errors       int                 `json:"errors"`
		Results      []replay.Result     `json:"results"`
		Findings     []reporting.Finding `json:"findings"`
	}{time.Now().UTC(), *oldURL, *candidateURL, len(results), same, different, errors, results, findings}

	var destination *os.File
	if *output != "" {
		destination, err = os.Create(*output)
		if err != nil {
			log.Fatalf("create output: %v", err)
		}
		defer destination.Close()
	} else {
		destination = os.Stdout
	}
	switch *format {
	case "json":
		encoder := json.NewEncoder(destination)
		encoder.SetIndent("", "  ")
		if err := encoder.Encode(resultSet); err != nil {
			log.Fatalf("write replay report: %v", err)
		}
	case "markdown":
		if _, err := fmt.Fprint(destination, reporting.Markdown(len(results), same, different, errors, findings)); err != nil {
			log.Fatalf("write markdown report: %v", err)
		}
	case "text":
		fmt.Fprintf(destination, "replayed=%d same=%d different=%d errors=%d findings=%d\n", len(results), same, different, errors, len(findings))
		for _, finding := range findings {
			fmt.Fprintf(destination, "%s: %s %s (%d requests)\n", finding.ID, finding.Path, finding.Key, finding.Count)
		}
	default:
		log.Fatalf("unsupported report format %q", *format)
	}
	fmt.Fprintf(os.Stderr, "replayed=%d same=%d different=%d errors=%d\n", len(results), same, different, errors)
	if *failOnDifference && (different > 0 || errors > 0) {
		if *output != "" {
			_ = destination.Close()
		}
		os.Exit(2)
	}
}
