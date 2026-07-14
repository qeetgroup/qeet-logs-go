// Package qeetlogs is the server-side Go SDK for Qeet Logs: ship logs, metrics,
// and traces to the ingest gateway; run LogQL++ queries and live-tail results;
// and manage tenant resources (API keys, alert rules, retention, dashboards,
// erasure, and more).
//
// Authenticate with a tenant API key (sent as the X-Qeet-Api-Key header); admin
// and query calls also accept a Qeet ID Bearer JWT. Never embed a key in client
// code. The package has no third-party dependencies — only the standard library.
//
//	client := qeetlogs.New(qeetlogs.Config{APIKey: os.Getenv("QEET_LOGS_API_KEY")})
//
//	// ship a log to the ingest gateway
//	_, err := client.Ingest.Log(ctx, qeetlogs.LogRecord{
//		Service: "payments", Level: "error", Message: "charge failed",
//	})
//
//	// query the query/admin API
//	res, err := client.Query.Query(ctx, qeetlogs.QueryParams{
//		Q: `SELECT service, count() FROM logs WHERE level="error" GROUP BY service`,
//	})
//
// Qeet Logs is split across two hosts — the ingest gateway (ingest.logs.qeet.in)
// and the query/admin API (api.logs.qeet.in). The client talks to both; only the
// Ingest service targets the gateway. Every resource sits directly on Client as a
// *XService field; the comment banners (Ingest / Query / Investigation /
// Administration) group them for documentation only.
package qeetlogs
