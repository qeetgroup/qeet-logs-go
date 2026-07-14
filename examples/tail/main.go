// Command tail live-tails error logs over a WebSocket until Ctrl-C.
//
//	QEET_LOGS_API_KEY=ql_… go run ./examples/tail
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"

	qeetlogs "github.com/qeetgroup/qeet-logs-go"
)

func main() {
	client := qeetlogs.New(qeetlogs.Config{
		APIKey:  os.Getenv("QEET_LOGS_API_KEY"),
		BaseURL: env("QEET_LOGS_API_URL", "https://api.logs.qeet.in"),
	})

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	fmt.Println("tailing error logs — Ctrl-C to stop")
	err := client.Tail.Tail(ctx, `TAIL FROM logs WHERE level="error"`, func(rec map[string]any) error {
		fmt.Printf("[%v] %v: %v\n", rec["service"], rec["level"], rec["message"])
		return nil
	})
	if err != nil {
		log.Fatal(err)
	}
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
