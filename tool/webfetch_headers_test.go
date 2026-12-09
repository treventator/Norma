package tool

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func fetchOnce(t *testing.T, cfg WebFetchConfig, url string) {
	t.Helper()
	in, _ := json.Marshal(map[string]any{"url": url})
	if _, err := NewWebFetch(cfg).Call(context.Background(), in, &ToolContext{}); err != nil {
		t.Fatal(err)
	}
}

func TestWebFetchHeadersAndDefaultUserAgent(t *testing.T) {
	var got http.Header
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Clone()
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()

	fetchOnce(t, WebFetchConfig{}, srv.URL)
	if got.Get("User-Agent") != "norma/0.4" {
		t.Fatalf("default User-Agent = %q", got.Get("User-Agent"))
	}
	fetchOnce(t, WebFetchConfig{Headers: http.Header{"User-Agent": {"custom/1"}, "Accept-Language": {"en-US"}}}, srv.URL)
	if got.Get("User-Agent") != "custom/1" || got.Get("Accept-Language") != "en-US" {
		t.Fatalf("configured headers not sent: %v", got)
	}
}

type countingRT struct {
	base http.RoundTripper
	n    *atomic.Int32
}

func (c countingRT) RoundTrip(r *http.Request) (*http.Response, error) {
	c.n.Add(1)
	return c.base.RoundTrip(r)
}

func TestWebFetchWrapTransport(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok")) }))
	defer srv.Close()
	var n atomic.Int32
	fetchOnce(t, WebFetchConfig{WrapTransport: func(base http.RoundTripper) http.RoundTripper {
		if base == nil {
			t.Fatal("WrapTransport was given a nil transport")
		}
		return countingRT{base, &n}
	}}, srv.URL)
	if n.Load() != 1 {
		t.Fatalf("wrapped transport saw %d requests, want 1", n.Load())
	}
}
