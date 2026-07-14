// Command query runs a LogQL++ query against the Qeet Logs query API.
//
//	QEET_LOGS_API_KEY=ql_… go run ./examples/query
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
		APIKey:  os.Getenv("QEET_LOGS_API_KEY"),
		BaseURL: env("QEET_LOGS_API_URL", "https://api.logs.qeet.in"),
	})
	ctx := context.Background()

	res, err := client.Query.Query(ctx, qeetlogs.QueryParams{
		Q:     `SELECT id, timestamp, service, level, message FROM logs WHERE level="error" LIMIT 20`,
		Limit: 20,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("columns=%v count=%d\n", res.Columns, res.Count)

	var entries []qeetlogs.LogEntry
	if err := res.Decode(&entries); err != nil {
		log.Fatal(err)
	}
	for _, e := range entries {
		fmt.Printf("%s  %-7s %s  %s\n", e.Timestamp.Format("15:04:05"), e.Level, e.Service, e.Message)
	}
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
