package qeetlogs

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

// Buffered-ingester tuning defaults.
const (
	defaultBufferBatchSize     = 100
	defaultBufferFlushInterval = 2 * time.Second
	defaultBufferMaxQueue      = 10000
)

// ErrBufferFull is passed to OnError when an event is dropped because the queue
// is saturated. Enqueue never blocks the caller — logging must not stall the
// request it observes.
var ErrBufferFull = errors.New("qeetlogs: buffered ingester queue full, event dropped")

// BufferOptions configures a BufferedIngester. The zero value is valid and uses
// the defaults (batch 100, flush every 2s, queue 10000, auto-enrich on).
type BufferOptions struct {
	// BatchSize flushes once this many records are buffered (default 100).
	BatchSize int
	// FlushInterval forces a periodic flush of whatever is buffered (default 2s).
	FlushInterval time.Duration
	// MaxQueue caps the in-memory queue; Enqueue drops when full (default 10000).
	MaxQueue int
	// OnError observes background send failures and dropped events (optional).
	OnError func(error)
	// DisableAutoEnrich skips DetectDefaults() environment enrichment.
	DisableAutoEnrich bool
}

// BufferedIngester is a non-blocking, batched wrapper around the Ingest service:
// Log/Enqueue return immediately, a background goroutine batches events and ships
// them via /v1/ingest/batch on a size or time trigger. Every event is enriched
// from the environment (unless disabled). Safe for concurrent use; call Close on
// shutdown to flush.
type BufferedIngester struct {
	svc      *IngestService
	defaults LogRecord
	ch       chan LogRecord
	flushReq chan chan struct{}
	mu       sync.RWMutex // guards closed and the send on ch (vs Close's close(ch))
	closed   bool
	closeCh  chan struct{}
	wg       sync.WaitGroup
	onError  func(error)
	batch    int
	interval time.Duration
}

// Buffered returns a started BufferedIngester bound to this client's ingest
// service. Call Close on shutdown to flush any buffered events.
func (c *Client) Buffered(opts BufferOptions) *BufferedIngester {
	if opts.BatchSize <= 0 {
		opts.BatchSize = defaultBufferBatchSize
	}
	if opts.FlushInterval <= 0 {
		opts.FlushInterval = defaultBufferFlushInterval
	}
	if opts.MaxQueue <= 0 {
		opts.MaxQueue = defaultBufferMaxQueue
	}
	b := &BufferedIngester{
		svc:      c.Ingest,
		ch:       make(chan LogRecord, opts.MaxQueue),
		flushReq: make(chan chan struct{}),
		closeCh:  make(chan struct{}),
		onError:  opts.OnError,
		batch:    opts.BatchSize,
		interval: opts.FlushInterval,
	}
	if !opts.DisableAutoEnrich {
		b.defaults = DetectDefaults()
	}
	b.wg.Add(1)
	go b.run()
	return b
}

// Enqueue queues a record for background delivery. It never blocks: if the queue
// is full the event is dropped and OnError is notified.
func (b *BufferedIngester) Enqueue(r LogRecord) {
	// RLock is held across the send so Close (which takes the write lock before
	// close(b.ch)) can never close the channel mid-send.
	b.mu.RLock()
	defer b.mu.RUnlock()
	if b.closed {
		return
	}
	applyDefaults(&r, b.defaults)
	select {
	case b.ch <- r:
	default:
		if b.onError != nil {
			b.onError(ErrBufferFull)
		}
	}
}

// Log is a convenience wrapper: enqueue one event with a level and optional flat
// attributes.
func (b *BufferedIngester) Log(service, level, message string, attrs map[string]any) {
	b.Enqueue(LogRecord{Service: service, Level: level, Message: message, Attributes: attrs})
}

// Flush blocks until everything queued so far has been sent (or ctx expires).
func (b *BufferedIngester) Flush(ctx context.Context) error {
	b.mu.RLock()
	closed := b.closed
	b.mu.RUnlock()
	if closed {
		return nil
	}
	done := make(chan struct{})
	select {
	case b.flushReq <- done:
	case <-ctx.Done():
		return ctx.Err()
	case <-b.closeCh:
		return nil
	}
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Close flushes remaining events and stops the worker. Idempotent.
func (b *BufferedIngester) Close() {
	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		return
	}
	b.closed = true
	close(b.ch)
	b.mu.Unlock()
	b.wg.Wait()
}

func (b *BufferedIngester) run() {
	defer b.wg.Done()
	defer close(b.closeCh)
	ticker := time.NewTicker(b.interval)
	defer ticker.Stop()

	buf := make([]LogRecord, 0, b.batch)
	flush := func() {
		if len(buf) == 0 {
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		if _, err := b.svc.Batch(ctx, buf); err != nil && b.onError != nil {
			b.onError(err)
		}
		cancel()
		buf = buf[:0]
	}

	for {
		select {
		case r, ok := <-b.ch:
			if !ok {
				flush()
				return
			}
			buf = append(buf, r)
			if len(buf) >= b.batch {
				flush()
			}
		case <-ticker.C:
			flush()
		case done := <-b.flushReq:
			flush()
			close(done)
		}
	}
}

// Recover captures a panic as a fatal event and re-panics. Use with defer at a
// goroutine boundary to auto-capture crashes:
//
//	defer buffered.Recover("payments")
//
// It records the panic value, flushes synchronously (best-effort, 5s budget),
// then re-panics so existing crash behaviour is preserved.
func (b *BufferedIngester) Recover(service string) {
	r := recover()
	if r == nil {
		return
	}
	b.Enqueue(LogRecord{
		Service:    service,
		Level:      "fatal",
		Message:    fmt.Sprintf("panic: %v", r),
		Attributes: map[string]any{"panic": true},
	})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	_ = b.Flush(ctx)
	cancel()
	panic(r)
}
