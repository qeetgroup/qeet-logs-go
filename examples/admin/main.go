// Command admin creates an API key, lists keys, then revokes it.
//
//	QEET_LOGS_API_KEY=ql_admin_… go run ./examples/admin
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
		APIKey:  os.Getenv("QEET_LOGS_API_KEY"), // needs the logs:admin scope
		BaseURL: env("QEET_LOGS_API_URL", "https://api.logs.qeet.in"),
	})
	ctx := context.Background()

	created, err := client.APIKeys.Create(ctx, qeetlogs.CreateAPIKeyInput{
		Name:   "ci-ingest",
		Scopes: []string{"logs:ingest"},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("created key %s (store this once): %s\n", created.ID, created.Key)

	keys, err := client.APIKeys.List(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("tenant has %d key(s)\n", len(keys))

	if err := client.APIKeys.Revoke(ctx, created.ID); err != nil {
		log.Fatal(err)
	}
	fmt.Println("revoked", created.ID)
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
