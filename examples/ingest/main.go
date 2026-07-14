// Command ingest ships a few log records to the Qeet Logs ingest gateway.
//
//	QEET_LOGS_API_KEY=ql_… go run ./examples/ingest
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	qeetlogs "github.com/qeetgroup/qeet-logs-go"
)

func main() {
	client := qeetlogs.New(qeetlogs.Config{
		APIKey:        os.Getenv("QEET_LOGS_API_KEY"),
		IngestBaseURL: env("QEET_LOGS_INGEST_URL", "https://ingest.logs.qeet.in"),
	})
	ctx := context.Background()

	// Single record.
	res, err := client.Ingest.Log(ctx, qeetlogs.LogRecord{
		Service:     "payments",
		Level:       "error",
		Message:     "stripe webhook signature mismatch",
		Environment: "production",
		Attributes:  map[string]any{"request_id": "req_xyz"},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("single: accepted=%d dropped=%d errors=%d\n", res.Accepted, res.Dropped, res.Errors)

	// Fluent builder with a generated trace id.
	if _, err := client.Ingest.New("checkout").
		Level("warn").
		Message("slow dependency").
		Attr("duration_ms", 850).
		NewTrace().
		Send(ctx); err != nil {
		log.Fatal(err)
	}

	// Batch (sent as NDJSON).
	batch, err := client.Ingest.Batch(ctx, []qeetlogs.LogRecord{
		{Service: "api", Level: "info", Message: "request processed"},
		{Service: "api", Level: "warn", Message: "retrying upstream"},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("batch: accepted=%d\n", batch.Accepted)
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
