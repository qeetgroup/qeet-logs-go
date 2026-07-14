# Contributing

Thanks for helping improve the Qeet Logs Go SDK.

## Ground rules

- **Zero third-party dependencies.** The SDK uses the standard library only —
  including the live-tail WebSocket client (`internal/wsclient`). Do not add a
  `require` to `go.mod`.
- **Match the backend, not just the spec.** Type request/response shapes by reading
  the real Qeet Logs handlers (and the split OpenAPI in `qeet-logs/api/openapi/`),
  not the spec's `additionalProperties: true` placeholders.
- **Two hosts.** Ingest calls go through the ingest transport (gateway host);
  everything else through the API transport. Wire new services in `client.go`
  accordingly.
- Run `make fmt vet test` before pushing.

## Adding a resource

1. **Model** — add request/response structs to the matching `*_models.go` (wire
   format is snake_case; keep server-assigned fields `omitempty`).
2. **Service** — add `type XService struct{ t *transport.Transport }` in a new
   `x.go` (or `admin_x.go`) with one method per endpoint. Use the transport sugar
   (`Get/Post/Put/Patch/Delete`); use `url.PathEscape` on path IDs; unwrap list
   envelopes (e.g. `{"keys": [...]}`) with a local anonymous struct.
3. **Wire it** — add the `*XService` field to `Client` and construct it in `New`
   with the correct transport (`apiT` for query/admin, `ingestT` for ingest).
4. **Test** — add a `*_test.go` using `httptest.Server` (see `sdk_test.go`) that
   asserts the method, path, headers, and body, and that the right host was hit.
5. **Document** — note the method in `README.md` and add a `CHANGELOG.md` entry.

## Releasing

Bump `internal/version/version.go` (and this changelog), tag `vX.Y.Z`, and push the
tag — the release workflow gates the build green and publishes a GitHub Release.
`go get` resolves the module directly from the tag.
