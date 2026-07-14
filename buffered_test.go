package qeetlogs

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// bufferedClient wires a client whose ingest host is srv and whose api host is
// unused (nil-safe for these tests).
func bufferedClient(t *testing.T, ingestURL string) *Client {
	t.Helper()
	return New(Config{APIKey: "qeel_test", BaseURL: ingestURL, IngestBaseURL: ingestURL})
}

func TestBufferedBatchesAndFlushes(t *testing.T) {
	var mu sync.Mutex
	var lines int
	var batches int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/ingest/batch" {
			t.Errorf("buffered ingester must use /v1/ingest/batch, got %s", r.URL.Path)
		}
		if ct := r.Header.Get("Content-Type"); ct != "application/x-ndjson" {
			t.Errorf("content-type = %q, want application/x-ndjson", ct)
		}
		atomic.AddInt32(&batches, 1)
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		lines += len(strings.Split(strings.TrimSpace(string(b)), "\n"))
		mu.Unlock()
		w.WriteHeader(http.StatusAccepted)
		_, _ = io.WriteString(w, `{"accepted":1}`)
	}))
	defer srv.Close()

	b := bufferedClient(t, srv.URL).Buffered(BufferOptions{
		BatchSize:         10,
		FlushInterval:     time.Hour, // rely on size + explicit flush
		DisableAutoEnrich: true,
	})
	for i := 0; i < 25; i++ {
		b.Log("api", "info", "event", map[string]any{"i": i})
	}
	if err := b.Flush(context.Background()); err != nil {
		t.Fatalf("Flush: %v", err)
	}
	b.Close()

	mu.Lock()
	defer mu.Unlock()
	if lines != 25 {
		t.Errorf("delivered %d lines, want 25", lines)
	}
	if atomic.LoadInt32(&batches) < 3 {
		t.Errorf("expected >=3 batches (25 @ size 10), got %d", batches)
	}
}

func TestBufferedEnqueueNeverBlocks(t *testing.T) {
	block := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-block
	}))
	defer srv.Close()
	defer close(block)

	var dropped int32
	b := bufferedClient(t, srv.URL).Buffered(BufferOptions{
		MaxQueue:          8,
		BatchSize:         1000,
		FlushInterval:     time.Hour,
		DisableAutoEnrich: true,
		OnError:           func(error) { atomic.AddInt32(&dropped, 1) },
	})

	done := make(chan struct{})
	go func() {
		for i := 0; i < 1000; i++ {
			b.Log("api", "info", "x", nil)
		}
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Enqueue blocked — buffered ingester must never stall the caller")
	}
	if atomic.LoadInt32(&dropped) == 0 {
		t.Error("expected drops with a saturated queue + hung server")
	}
}

func TestBufferedEnrichmentDefaults(t *testing.T) {
	t.Setenv("QEET_LOGS_SERVICE", "checkout")
	t.Setenv("GIT_SHA", "deadbeef")

	var got map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		line := strings.SplitN(strings.TrimSpace(string(body)), "\n", 2)[0]
		_ = json.Unmarshal([]byte(line), &got)
		w.WriteHeader(http.StatusAccepted)
	}))
	defer srv.Close()

	b := bufferedClient(t, srv.URL).Buffered(BufferOptions{FlushInterval: time.Hour})
	b.Enqueue(LogRecord{Message: "no service set"}) // service comes from env
	_ = b.Flush(context.Background())
	b.Close()

	if got["service"] != "checkout" {
		t.Errorf("service = %v, want checkout (from env)", got["service"])
	}
	if got["git_sha"] != "deadbeef" {
		t.Errorf("git_sha = %v, want deadbeef (from env)", got["git_sha"])
	}
}

func TestBufferedConcurrentEnqueueDuringClose(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusAccepted)
	}))
	defer srv.Close()

	b := bufferedClient(t, srv.URL).Buffered(BufferOptions{DisableAutoEnrich: true})
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 200; j++ {
				b.Log("api", "info", "x", nil) // must not panic when Close races
			}
		}()
	}
	time.Sleep(3 * time.Millisecond)
	b.Close()
	wg.Wait()
}
