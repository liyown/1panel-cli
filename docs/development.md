# Development

Prerequisites are Go 1.26+, `curl`, and optionally GoReleaser. Run:

```sh
gofmt -w .
go test ./...
go test -race ./...
go vet ./...
go build ./...
```

Read-only integration coverage is opt-in:

```sh
ONEPANEL_TEST_BASE_URL=https://panel.example.com \
ONEPANEL_TEST_API_KEY=... \
go test -tags=integration ./...
```

`make generate` downloads the current `dev-v2` Core Swagger and runs pinned `oapi-codegen`. Generation is atomic: a schema failure leaves existing generated files untouched and reports that handwritten adapters remain active. Known upstream schema failures are documented in `api-compatibility.md`.

All network methods accept `context.Context`. Add `httptest` cases for response envelopes, timeouts and streaming whenever an endpoint adapter changes. Do not add destructive integration tests.
