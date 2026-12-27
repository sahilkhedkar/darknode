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
)

func runReplay(args []string) {
	flags := flag.NewFlagSet("replay", flag.ExitOnError)
	recordings := flags.String("recordings", "./recordings", "recording directory")
	oldURL := flags.String("old", "", "old version base URL")
	candidateURL := flags.String("candidate", "", "candidate version base URL")
	output := flags.String("output", "", "optional JSON output file")
	concurrency := flags.Int("concurrency", 4, "maximum concurrent requests")
	timeout := flags.Duration("timeout", 10*time.Second, "per-request timeout")
	latencyThreshold := flags.Float64("latency-threshold-ms", 50, "candidate latency increase required to report a regression")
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
	})
	if err != nil {
		log.Fatal(err)
	}
	results := runner.RunWithNoise(context.Background(), records, *latencyThreshold)
	replay.SortResults(results)
	same, different, errors := replay.Summary(results)
	resultSet := struct {
		GeneratedAt  time.Time       `json:"generated_at"`
		OldURL       string          `json:"old_url"`
		CandidateURL string          `json:"candidate_url"`
		Total        int             `json:"total"`
		Same         int             `json:"same"`
		Different    int             `json:"different"`
		Errors       int             `json:"errors"`
		Results      []replay.Result `json:"results"`
	}{time.Now().UTC(), *oldURL, *candidateURL, len(results), same, different, errors, results}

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
	encoder := json.NewEncoder(destination)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(resultSet); err != nil {
		log.Fatalf("write replay report: %v", err)
	}
	fmt.Fprintf(os.Stderr, "replayed=%d same=%d different=%d errors=%d\n", len(results), same, different, errors)
}
