package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/sahilkhedkar/darknode/internal/capture"
)

func runCleanup(args []string) {
	flags := flag.NewFlagSet("cleanup", flag.ExitOnError)
	recordings := flags.String("recordings", "./recordings", "recording directory")
	retention := flags.String("retention", "30d", "maximum recording age, e.g. 30d or 720h")
	apply := flags.Bool("apply", false, "delete expired recordings; without this flag only preview")
	postgresDSN := flags.String("postgres-dsn", "", "optional Postgres DSN to clean metadata")
	flags.Parse(args)
	retentionDuration, err := parseRetention(*retention)
	if err != nil || retentionDuration <= 0 {
		log.Fatalf("invalid retention %q; use a positive duration such as 30d or 720h", *retention)
	}
	store, err := capture.NewFileStore(*recordings)
	if err != nil {
		log.Fatalf("open recordings: %v", err)
	}
	cutoff := time.Now().Add(-retentionDuration)
	fileCount, err := store.DeleteOlderThan(cutoff, !*apply)
	if err != nil {
		log.Fatalf("clean file recordings: %v", err)
	}
	metadataCount := 0
	if *postgresDSN != "" {
		metadata, err := capture.NewPostgresStore(context.Background(), *postgresDSN)
		if err != nil {
			log.Fatalf("connect to Postgres: %v", err)
		}
		metadataCount, err = metadata.DeleteBefore(context.Background(), cutoff, !*apply)
		_ = metadata.Close()
		if err != nil {
			log.Fatalf("clean Postgres recordings: %v", err)
		}
	}
	action := "would delete"
	if *apply {
		action = "deleted"
	}
	fmt.Printf("%s %d file recordings and %d metadata rows older than %s\n", action, fileCount, metadataCount, cutoff.UTC().Format(time.RFC3339))
}

func parseRetention(value string) (time.Duration, error) {
	trimmed := strings.TrimSpace(strings.ToLower(value))
	if strings.HasSuffix(trimmed, "d") {
		days, err := strconv.ParseFloat(strings.TrimSuffix(trimmed, "d"), 64)
		if err != nil {
			return 0, err
		}
		return time.Duration(days * float64(24*time.Hour)), nil
	}
	return time.ParseDuration(trimmed)
}

func runRedactPreview(args []string) {
	flags := flag.NewFlagSet("redact-preview", flag.ExitOnError)
	value := flags.String("value", "", "value to redact")
	jsonPaths := flags.String("redact-json-paths", "", "comma-separated JSON paths")
	flags.Parse(args)
	result := capture.Redact(*value)
	result = capture.RedactJSONPaths(result, splitPaths(*jsonPaths))
	fmt.Println(result)
}
