# AGENTS.md — ProofChain Go Service

## Scope

Go service providing blockchain-anchored document attestation, event streaming, certificates, and identity management for the ProofChain platform.

This is the **Go service** (backend API + gRPC ingestion), distinct from `proofchain-sdks/go/` which is the **client SDK**.

## Conventions

### Code Style
- Go 1.26+; SDK module: `github.com/ProofChainZA/proofchain-go/proofchain/v3` (nested `proofchain/go.mod`; the root `go.mod` only covers `examples/`)
- **Resource pattern**: each domain has a `*Resource` struct with HTTP client reference (e.g., `DocumentsResource`, `EventsResource`).
- **Constructor pattern**: `NewClient(apiKey, opts...) (*Client, error)`, `NewClientFromEnv(opts...)`, `NewEndUserClient(token, tenant, opts...)`, `NewIngestionClient(...)`, `NewGRPCClient(...)` — all return `(T, error)`; the error is a rejected base URL / endpoint.
- **Functional options**: `HTTPClientOption` for configuring base URL, timeouts, retries, `WithInsecureHTTP()`.
- **Transport security**: base URLs must be `https://` (plain `http://` only for loopback hosts or with the explicit insecure option); redirects are never followed; gRPC always uses TLS ≥1.2 unless `WithInsecurePlaintext()` targets a loopback endpoint.
- **Path identifiers**: every caller-supplied path segment goes through `seg()` (`url.PathEscape`); query parameters use `url.Values`.
- **Secrets**: clients and `CreatedAPIKey` redact the key in `String()`/`%v`/`%#v`; `CreateAPIKey` requires non-admin scopes and defaults to a 90-day expiry; there is no key export.
- **Webhooks**: verify deliveries with `VerifyWebhookSignature(secret, rawBody, header)` (`X-Webhook-Signature: sha256=<hex>`).
- **Context-first**: all public methods accept `context.Context` as first argument.
- **Error handling**: return `(T, error)`; never panic in library code.

### Types
- **Custom `Timestamp` type**: handles multiple JSON date formats (RFC3339, RFC3339Nano, zone-less, date-only). Use it for every time field in a *response* struct; the API returns some timestamps without a zone, which `time.Time` cannot decode. Request structs keep `time.Time`.
- **String enums**: use typed constants (e.g., `AttestationMode`, `EventStatus`, `ChannelState`).
- **Pointer fields for optional values**: e.g., `*string`, `*Timestamp` for omitempty.

### gRPC
- Protobuf definitions in `proofchain/pb/`
- Generated files: `*.pb.go`, `*_grpc.pb.go` — do not hand-edit.
- Regenerate with: `protoc --go_out=. --go-grpc_out=. <proto file>`

### Testing
- Unit tests: `*_test.go` alongside source files.
- Use `httptest` for HTTP client mocking.
- Examples in `examples/` directory (quickstart, csv_ingest, channels).

## Anti-Patterns

- **NO `panic` in production code** — always return errors.
- **NO hardcoded API keys** — use `NewClientFromEnv()` or pass via options.
- **NO ignoring errors** from HTTP requests — always check `err != nil`.
- **NO manual JSON parsing** — use struct tags and `json.Unmarshal`.
- **NO breaking changes to public API** without a major version bump. A major bump changes the module path suffix (`/v3` -> `/v4`) in `proofchain/go.mod`, every import and the root `go.mod` replace, and `MAJOR` in `.github/workflows/ci.yml` (the release job rejects a module path that doesn't match it), and is released by hand: the release workflow refuses breaking commits.
- **NO mixing SDK and service concerns**: this is the service, not the client SDK.

## Dependencies

- **Core**: `google.golang.org/grpc` v1.83.2 (`golang.org/x/net` v0.62.0)
- **Protobuf**: `google.golang.org/protobuf` v1.36.11
- **Standard library only** for HTTP client (no external HTTP libs).

## Testing

```bash
go test ./...                 # live API tests run only with PROOFCHAIN_LIVE_TESTS=1 and PROOFCHAIN_API_KEY
go run golang.org/x/vuln/cmd/govulncheck@latest ./...
go vet ./...
go fmt ./...
```

- Run tests before any commit.
- Use `go mod tidy` to clean dependencies.
- Verify examples compile: `go build ./examples/...`

## Examples

```
proofchain/client.go          # Main client constructor
proofchain/types.go           # Shared types and enums
proofchain/documents.go       # Document attestation resource
proofchain/events.go          # Event management resource
proofchain/channels.go        # State channel resource
proofchain/certificates.go    # Certificate resource
proofchain/grpc.go            # gRPC client methods
proofchain/pb/                # Protobuf generated code
examples/quickstart/main.go   # Basic usage example
```

## Releasing

The module lives in `proofchain/`, so Go resolves versions from tags prefixed with that directory: `proofchain/v3.1.0`. Plain `v3.1.0` tags are ignored by Go. Pushes to `main` are tagged and released by the `release` job in `.github/workflows/ci.yml` (after the checks pass) using `ietf-tools/semver-action` with `prefix: proofchain/` and Conventional Commit subjects (`feat` = minor, `fix`/`perf` = patch, anything else = no release). The workflow cannot create the first tag of a major, so push `proofchain/v3.0.0` by hand after the module path change is merged (it skips until that tag exists). A breaking change (`!` or `BREAKING CHANGE`) fails the workflow, because it needs a new major module path and a manual tag.
