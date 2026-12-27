package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/sahilkhedkar/darknode/internal/capture"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "replay" {
		runReplay(os.Args[2:])
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "cleanup" {
		runCleanup(os.Args[2:])
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "redact-preview" {
		runRedactPreview(os.Args[2:])
		return
	}
	runProxy()
}

func runProxy() {
	listen := flag.String("listen", ":8080", "proxy listen address")
	upstream := flag.String("upstream", "http://demo-api:8000", "upstream API URL")
	recordings := flag.String("recordings", "./recordings", "recording directory")
	sampleRate := flag.Float64("sample-rate", 1, "fraction of eligible requests to record")
	postgresDSN := flag.String("postgres-dsn", "", "optional Postgres DSN for recording metadata")
	jsonPaths := flag.String("redact-json-paths", "", "comma-separated JSON paths to redact")
	maxBodyBytes := flag.Int("max-body-bytes", 1<<20, "maximum response body bytes to persist")
	flag.Parse()

	target, err := url.Parse(*upstream)
	if err != nil {
		log.Fatalf("parse upstream: %v", err)
	}
	store, err := capture.NewFileStore(*recordings)
	if err != nil {
		log.Fatalf("create recording store: %v", err)
	}
	var metadata *capture.PostgresStore
	if *postgresDSN != "" {
		metadata, err = capture.NewPostgresStore(context.Background(), *postgresDSN)
		if err != nil {
			log.Fatalf("connect to Postgres: %v", err)
		}
		defer metadata.Close()
	}
	recorder := capture.NewRecorder(capture.NewMultiStore(store, metadata), 1024)
	defer recorder.Close()

	proxy := capture.NewProxy(target, recorder, capture.Config{SampleRate: *sampleRate, RedactJSONPath: splitPaths(*jsonPaths), MaxBodyBytes: *maxBodyBytes})
	log.Printf("capture proxy listening on %s, forwarding to %s", *listen, target)
	mux := http.NewServeMux()
	mux.HandleFunc("/metrics", func(w http.ResponseWriter, _ *http.Request) {
		stats := recorder.Stats()
		w.Header().Set("Content-Type", "text/plain; version=0.0.4")
		_, _ = fmt.Fprintf(w, "traffic_replay_records_queued_total %d\n", stats.Queued)
		_, _ = fmt.Fprintf(w, "traffic_replay_records_persisted_total %d\n", stats.Persisted)
		_, _ = fmt.Fprintf(w, "traffic_replay_records_dropped_total %d\n", stats.Dropped)
		_, _ = fmt.Fprintf(w, "traffic_replay_storage_errors_total %d\n", stats.StorageErrors)
	})
	mux.Handle("/", proxy)
	server := &http.Server{Addr: *listen, Handler: mux}
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("proxy server: %v", err)
		}
	}()
	<-stop
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = server.Shutdown(ctx)
}

func splitPaths(value string) []string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	parts := strings.Split(value, ",")
	paths := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			paths = append(paths, trimmed)
		}
	}
	return paths
}
