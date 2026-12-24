package main

import (
	"flag"
	"log"
	"net/http"
	"net/url"

	"github.com/sahilkhedkar/darknode/internal/capture"
)

func main() {
	listen := flag.String("listen", ":8080", "proxy listen address")
	upstream := flag.String("upstream", "http://demo-api:8000", "upstream API URL")
	recordings := flag.String("recordings", "./recordings", "recording directory")
	sampleRate := flag.Float64("sample-rate", 1, "fraction of eligible requests to record")
	flag.Parse()

	target, err := url.Parse(*upstream)
	if err != nil {
		log.Fatalf("parse upstream: %v", err)
	}
	store, err := capture.NewFileStore(*recordings)
	if err != nil {
		log.Fatalf("create recording store: %v", err)
	}
	recorder := capture.NewRecorder(store, 1024)
	defer recorder.Close()

	proxy := capture.NewProxy(target, recorder, capture.Config{SampleRate: *sampleRate})
	log.Printf("capture proxy listening on %s, forwarding to %s", *listen, target)
	log.Fatal(http.ListenAndServe(*listen, proxy))
}
