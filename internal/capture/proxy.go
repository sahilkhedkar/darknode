package capture

import (
	"bytes"
	"io"
	"math/rand"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"time"
)

type Config struct {
	SampleRate     float64
	Random         *rand.Rand
	Transport      http.RoundTripper
	RedactJSONPath []string
	MaxBodyBytes   int
}

type Proxy struct {
	target   *url.URL
	recorder *Recorder
	config   Config
}

func NewProxy(target *url.URL, recorder *Recorder, config Config) *Proxy {
	if config.SampleRate < 0 {
		config.SampleRate = 0
	}
	if config.SampleRate > 1 {
		config.SampleRate = 1
	}
	if config.Random == nil {
		config.Random = rand.New(rand.NewSource(time.Now().UnixNano()))
	}
	if config.MaxBodyBytes <= 0 {
		config.MaxBodyBytes = 1 << 20
	}
	return &Proxy{target: target, recorder: recorder, config: config}
}

func (p *Proxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet || p.config.Random.Float64() >= p.config.SampleRate {
		p.forward(w, r, nil)
		return
	}

	started := time.Now()
	requestHeaders := RedactHeaders(r.Header)
	requestPath := Redact(r.URL.Path)
	requestQuery := Redact(r.URL.RawQuery)
	proxy := p.newReverseProxy(func(response *http.Response) error {
		body, err := io.ReadAll(response.Body)
		if err != nil {
			return err
		}
		_ = response.Body.Close()
		response.Body = io.NopCloser(bytes.NewReader(body))
		bodyText := string(body)
		bodyTruncated := false
		if len(body) > p.config.MaxBodyBytes {
			bodyText = "[REDACTED_BODY_TOO_LARGE]"
			bodyTruncated = true
		}
		captured := Record{
			ID:              p.recorder.NextID(started),
			Method:          r.Method,
			Path:            requestPath,
			Query:           requestQuery,
			RequestHeaders:  requestHeaders,
			ResponseStatus:  response.StatusCode,
			ResponseHeaders: RedactHeaders(response.Header),
			ResponseBody:    RedactJSONPaths(Redact(bodyText), p.config.RedactJSONPath),
			BodyTruncated:   bodyTruncated,
			DurationMS:      float64(time.Since(started).Microseconds()) / 1000,
			CapturedAt:      started.UTC(),
			SchemaVersion:   1,
		}
		p.recorder.Submit(captured)
		return nil
	})
	proxy.ServeHTTP(w, r)
}

func (p *Proxy) forward(w http.ResponseWriter, r *http.Request, modify func(*http.Response) error) {
	p.newReverseProxy(modify).ServeHTTP(w, r)
}

func (p *Proxy) newReverseProxy(modify func(*http.Response) error) *httputil.ReverseProxy {
	proxy := httputil.NewSingleHostReverseProxy(p.target)
	proxy.ErrorHandler = func(w http.ResponseWriter, _ *http.Request, _ error) {
		http.Error(w, "upstream unavailable", http.StatusBadGateway)
	}
	proxy.ModifyResponse = modify
	proxy.Transport = p.config.Transport
	proxy.Director = func(r *http.Request) {
		r.URL.Scheme = p.target.Scheme
		r.URL.Host = p.target.Host
		r.Host = p.target.Host
		r.URL.Path = strings.TrimSuffix(p.target.Path, "/") + "/" + strings.TrimPrefix(r.URL.Path, "/")
	}
	return proxy
}
