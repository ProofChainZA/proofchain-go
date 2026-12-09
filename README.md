# ProofChain Go SDK

Official Go SDK for [ProofChain](https://proofchain.co.za) - blockchain-anchored document attestation.

> New to the ProofChain platform? Start with
> `proofchain-infra/docs/ONBOARDING.md`, then
> `proofchain-infra/docs/ARCHITECTURE.md`.
>
> **This repo holds two Go modules.** The SDK lives in `proofchain/` (its own
> `go.mod`); the root module only holds `examples/` and resolves the SDK through
> a `replace` directive. Run `go build` / `go test` from inside `proofchain/`;
> `go build ./...` from the root compiles the examples.

## Installation

```bash
go get github.com/ProofChainZA/proofchain-go/proofchain/v3
```

## Quick Start

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/ProofChainZA/proofchain-go/proofchain/v3"
)

func main() {
    // Create client (server-side only — an API key must never ship in a
    // browser or mobile bundle; use NewEndUserClient with a user JWT there).
    client, err := proofchain.NewClient("your-api-key")
    if err != nil {
        log.Fatal(err)
    }

    // Attest a document
    result, err := client.Documents.Attest(context.Background(), &proofchain.AttestRequest{
        FilePath:  "contract.pdf",
        UserID:    "user@example.com",
        EventType: "contract_signed",
    })
    if err != nil {
        log.Fatal(err)
    }

    fmt.Printf("IPFS Hash: %s\n", result.IPFSHash)
    fmt.Printf("Verify URL: %s\n", result.VerifyURL)

    // Verify
    verification, err := client.Verify(context.Background(), result.IPFSHash)
    if err != nil {
        log.Fatal(err)
    }

    fmt.Printf("Valid: %v\n", verification.Valid)
}
```

## High-Performance Ingestion

For maximum throughput, use the dedicated `IngestionClient` which connects directly to the Rust ingestion API:

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/ProofChainZA/proofchain-go/proofchain/v3"
)

func main() {
    // Create high-performance ingestion client
    ingestion, err := proofchain.NewIngestionClient("your-api-key")
    if err != nil {
        log.Fatal(err)
    }
    ctx := context.Background()

    // Single event (immediate attestation)
    result, err := ingestion.Ingest(ctx, &proofchain.IngestEventRequest{
        UserID:    "user-123",
        EventType: "purchase",
        Data:      map[string]interface{}{"amount": 99.99, "product": "widget"},
    })
    if err != nil {
        log.Fatal(err)
    }

    fmt.Printf("Event ID: %s\n", result.EventID)
    fmt.Printf("Certificate: %s\n", result.CertificateID)

    // Batch events (up to 1000 per request)
    batchResult, err := ingestion.IngestBatch(ctx, &proofchain.BatchIngestRequest{
        Events: []proofchain.IngestEventRequest{
            {UserID: "user-1", EventType: "click", Data: map[string]interface{}{"page": "/home"}},
            {UserID: "user-2", EventType: "click", Data: map[string]interface{}{"page": "/products"}},
        },
    })
    if err != nil {
        log.Fatal(err)
    }

    fmt.Printf("Queued: %d\n", batchResult.Queued)
    fmt.Printf("Failed: %d\n", batchResult.Failed)
}
```

## gRPC Multi-Stream Mode (Maximum Throughput)

For maximum throughput (1000+ events/sec), use gRPC multi-stream mode which creates
parallel connections to distribute load across server pods:

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/ProofChainZA/proofchain-go/proofchain/v3"
)

func main() {
    // Create multi-stream client with 8 parallel streams
    client, err := proofchain.NewMultiStreamClient("your-api-key",
        proofchain.WithNumStreams(8),
        proofchain.WithGRPCEndpoint("grpc.proofchain.co.za:443"),
    )
    if err != nil {
        log.Fatal(err)
    }
    defer client.Close()

    // Start streaming
    ctx := context.Background()
    client.Start(ctx)

    // Send 100,000 events
    for i := 0; i < 100000; i++ {
        client.SendBlocking(&proofchain.GRPCEvent{
            UserID:    fmt.Sprintf("user-%d", i%1000),
            EventType: "user.action",
            Data: map[string]interface{}{
                "action": "click",
                "index":  i,
            },
        })
    }

    // Flush and get stats
    stats, err := client.Flush()
    if err != nil {
        log.Fatal(err)
    }

    fmt.Printf("Sent: %d events\n", stats.TotalSent)
    fmt.Printf("Success: %d, Failed: %d\n", stats.TotalSuccess, stats.TotalFailed)
    fmt.Printf("Duration: %v\n", stats.Duration)
    fmt.Printf("Rate: %.2f events/sec\n", stats.EventsPerSec)
}
```

### Lower-Level gRPC Streaming

For more control, use the `GRPCClient` directly:

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/ProofChainZA/proofchain-go/proofchain/v3"
)

func main() {
    // Create gRPC client with 4 parallel streams
    // TLS (1.2+) is always used; WithInsecurePlaintext() only works for loopback.
    client, err := proofchain.NewGRPCClient("your-api-key",
        proofchain.WithNumStreams(4),
    )
    if err != nil {
        log.Fatal(err)
    }

    // Connect
    ctx := context.Background()
    if err := client.Connect(ctx); err != nil {
        log.Fatal(err)
    }
    defer client.Close()

    // Create event channel
    events := make(chan *proofchain.GRPCEvent, 1000)

    // Send events in goroutine
    go func() {
        for i := 0; i < 10000; i++ {
            events <- &proofchain.GRPCEvent{
                UserID:    fmt.Sprintf("user-%d", i%100),
                EventType: "action",
                Data:      map[string]interface{}{"index": i},
            }
        }
        close(events)
    }()

    // Stream and get stats
    stats, err := client.StreamEvents(ctx, events)
    if err != nil {
        log.Fatal(err)
    }

    fmt.Printf("Rate: %.2f events/sec\n", stats.EventsPerSec)
}
```

## State Channels (High-Volume Streaming)

For high-throughput scenarios (100K+ events/sec):

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/ProofChainZA/proofchain-go/proofchain/v3"
)

func main() {
    client, err := proofchain.NewClient("your-api-key")
    if err != nil {
        log.Fatal(err)
    }
    ctx := context.Background()

    // Create a state channel
    channel, err := client.Channels.Create(ctx, &proofchain.CreateChannelRequest{
        Name: "iot-sensors",
    })
    if err != nil {
        log.Fatal(err)
    }

    // Stream events
    for i := 0; i < 1000; i++ {
        _, err := client.Channels.Stream(ctx, channel.ChannelID, &proofchain.StreamEventRequest{
            EventType: "sensor_reading",
            UserID:    "sensor-001",
            Data: map[string]interface{}{
                "temperature": 22.5,
                "humidity":    65.0,
            },
        })
        if err != nil {
            log.Printf("Stream error: %v", err)
        }
    }

    // Settle on-chain
    settlement, err := client.Channels.Settle(ctx, channel.ChannelID)
    if err != nil {
        log.Fatal(err)
    }

    fmt.Printf("TX Hash: %s\n", settlement.TxHash)
    fmt.Printf("Events Settled: %d\n", settlement.EventCount)
}
```

## Features

### Documents

```go
// Attest a file
result, err := client.Documents.Attest(ctx, &proofchain.AttestRequest{
    FilePath:  "document.pdf",
    UserID:    "user@example.com",
    EventType: "document_uploaded",
    Metadata:  map[string]interface{}{"department": "legal"},
})

// Attest raw bytes
result, err := client.Documents.AttestBytes(ctx, &proofchain.AttestBytesRequest{
    Content:   []byte("raw content"),
    Filename:  "data.json",
    UserID:    "user@example.com",
})

// Get document by hash
doc, err := client.Documents.Get(ctx, "Qm...")
```

### Events

```go
// Create an event
event, err := client.Events.Create(ctx, &proofchain.CreateEventRequest{
    EventType: "user_action",
    UserID:    "user123",
    Data:      map[string]interface{}{"action": "login"},
})

// List events
events, err := client.Events.List(ctx, &proofchain.ListEventsRequest{
    UserID: "user123",
    Limit:  100,
})

// Search events
results, err := client.Events.Search(ctx, &proofchain.SearchRequest{
    Query:     "login",
    StartDate: "2024-01-01",
    EndDate:   "2024-12-31",
})
```

### Verification

```go
// Verify by IPFS hash
result, err := client.Verify(ctx, "Qm...")

// Check result
if result.Valid {
    fmt.Printf("Verified at: %s\n", result.Timestamp)
    fmt.Printf("Blockchain TX: %s\n", result.BlockchainTx)
}
```

### Certificates

```go
// Issue a certificate
cert, err := client.Certificates.Issue(ctx, &proofchain.IssueCertificateRequest{
    RecipientName:  "John Doe",
    RecipientEmail: "john@example.com",
    Title:          "Course Completion",
    Description:    "Completed Go Fundamentals",
    Metadata:       map[string]interface{}{"course_id": "GO101"},
})

fmt.Printf("Certificate ID: %s\n", cert.CertificateID)
fmt.Printf("QR Code: %s\n", cert.QRCodeURL)

// Revoke
_, err = client.Certificates.Revoke(ctx, cert.CertificateID, "Issued in error")
```

### Webhooks

```go
// Register a webhook
webhook, err := client.Webhooks.Create(ctx, &proofchain.CreateWebhookRequest{
    URL:    "https://your-app.com/webhook",
    Events: []string{"document.attested", "channel.settled"},
    Secret: "your-secret",
})

// List webhooks
webhooks, err := client.Webhooks.List(ctx)

// Delete
err = client.Webhooks.Delete(ctx, webhook.ID)

// Verify a delivery in your HTTP handler. Pass the raw request body; the
// signature is HMAC-SHA256 over those exact bytes (header "sha256=<hex>").
func handler(w http.ResponseWriter, r *http.Request) {
    body, _ := io.ReadAll(r.Body)
    if err := proofchain.VerifyWebhookSignature(secret, body, r.Header.Get(proofchain.WebhookSignatureHeader)); err != nil {
        http.Error(w, "bad signature", http.StatusUnauthorized)
        return
    }
    // ... handle event
}
```

### Rewards: vouchers (gift cards)

- Voucher rewards (`RewardType: "voucher"`, gift cards fulfilled off-chain by Tremendous) set `Value`, `ValueCurrency` and `VoucherProductIDs` and/or `VoucherCampaignID` on `CreateRewardDefinitionRequest` (the same fields apply to `UpdateDefinition`). `ListVoucherProducts(ctx, &ListVoucherProductsParams{Country: "GB", Currency: "GBP"})` calls `GET /rewards/voucher-products` (both filters optional, one ISO code each; 503 when the provider is not configured). `EarnedReward.VoucherOrderID` carries the provider order id for support.
- Choose your own: several `VoucherProductIDs` (or `VoucherAllFeeFree`, the `"ALL_FEE_FREE"` sentinel the server expands to every fee-free product fitting `Value` in `ValueCurrency`) let the fan pick on the redemption page. Optional `VoucherLanguage` (ISO-639-1, e.g. `"fr"`) translates that page and `VoucherMessage` (≤1000 chars) is shown on it. `ListVoucherProductsParams` also takes comma-separated `Category` / `Subcategory` (categories include charity, PayPal and prepaid cards where the account offers them) and `FeeFree *bool` (nil = all; a pointer to `false` sends `fee_free=false`). `VoucherProduct` adds `Description`, `Disclosure`, `UsageInstructions` and `FeeFree`; `Disclosure` is provider HTML—sanitize before rendering.
- `ClaimVoucher(ctx, earnedRewardID, nil)` posts to `/rewards/earned/{id}/claim` with no body (link delivery, no `wallet_address`) and returns `ClaimVoucherResult{Success, RewardID, Status, RedemptionURL *string, ExpiresAt, DeliveryMethod, DeliveryStatus}`. It works once the voucher is `awaiting_claim` and may be repeated after `claimed`; each link claim returns a fresh link. `RedemptionURL` is a secret—open it directly and never persist, log, or cache it. 409 means the voucher is not issued yet or was revoked/failed.
- Email/SMS delivery: set `VoucherDeliveryMethods` (`VoucherDeliveryLink`, `VoucherDeliveryEmail`, `VoucherDeliverySMS`; omitted = link only) on the definition. Including email or SMS means the gift card is bought when the fan claims and supplies their details, so funds are committed at claim, not when earned. Claim with `ClaimVoucher(ctx, id, &VoucherDelivery{Method: VoucherDeliveryEmail, Email: "fan@example.com", Name: "Sam"})` or `&VoucherDelivery{Method: VoucherDeliverySMS, Phone: "+447911123456"}` (E.164); the provider sends the gift card and `RedemptionURL` is nil. The contact details are sent nested under `delivery` straight to the provider and are never stored, logged or audited by Proofchain—don't log or cache them yourself. Re-claiming with the same method is allowed only after a delivery failure (re-sends to the new address). Errors carry a `code`: 422 `voucher_delivery_not_allowed` / `voucher_recipient_invalid`, 409 `voucher_delivery_conflict` / `voucher_already_delivered` / `voucher_unavailable` / `voucher_claim_in_progress`, 503 `voucher_funds_unavailable` (retry later).
- Delivery tracking: `EarnedReward` adds `VoucherDeliveryMethod`, `VoucherDeliveryStatus` (`pending`, `delivered`, `failed`, `canceled`, `flagged`, `blocked`), `VoucherDeliveryFailure` (e.g. `invalid_email`) and `VoucherStatusUpdatedAt` (nil until ordered). The provider does not report redemption, only delivery. Subscribe tenant webhooks to `reward.voucher.claimed` and `reward.voucher.delivery_updated` for changes (no contact details in payloads).

### FanScore: badges, next badge and leagues

- `FanScoreTiers.ListTiers(ctx, &ListTiersOptions{IncludeInactive: &yes})` calls `GET /fanscore/tiers` (`include_inactive` is sent only when the pointer is non-nil; the server default is active ladders only) and `GetTierSet(ctx, id)` calls `GET /fanscore/tiers/{id}`. Each `FanScoreTier` has a stable `Key` (drive badge visuals from it; `Name` may be renamed) and optional `Metadata`, the tenant's free-form display config.
- `FanScoreProfiles.GetMyProfile(ctx, profile)` returns the fan's envelope; `profile.Tier()` and `profile.League()` decode the `tier` and `league` blocks from `Extra` and return nil without error when the profile omits them. Each `FanScoreTierStanding` carries the current badge (`Key`, `Metadata`, absolute `Cutoff`; nil below the lowest badge), `Next` (`MinScore`, `PointsNeeded`), `Progress` (0..1) and the full `Ladder` in absolute bands. A nil `Next`/`Progress` means the fan holds the top badge or progress cannot be resolved yet, not zero.
- `FanScoreLeagues.GetMyLeague(ctx, cohortID)` calls `GET /fanscore/leagues/{cohort_id}/me` with an end-user token; 404 means no assignment yet.
- `FanScoreLeagues.GetMyStanding(ctx, cohortID, around)` calls `GET /fanscore/leagues/{cohort_id}/me/standing` with an end-user token: rank, projected `Zone`, `PlacesFromPromotion` / `PlacesAboveRelegation`, last month's `Previous` result and `around` fans either side (`Neighbours`; pass -1 for the server default of 2). A fan who has scored but has not been placed yet gets `Provisional: true` (the league they would be placed in if the month ended now, plus `PlacementCutoffScore`); 404 means no league and no score this month.

## Error Handling

```go
result, err := client.Documents.Attest(ctx, req)
if err != nil {
    switch e := err.(type) {
    case *proofchain.AuthenticationError:
        log.Fatal("Invalid API key")
    case *proofchain.RateLimitError:
        log.Printf("Rate limited, retry after %d seconds", e.RetryAfter)
    case *proofchain.ValidationError:
        log.Printf("Validation error: %s", e.Message)
    case *proofchain.NotFoundError:
        log.Fatal("Resource not found")
    default:
        log.Fatalf("API error: %v", err)
    }
}
```

## Configuration

```go
// Custom configuration. Base URLs must be https:// — http:// is only accepted
// for loopback hosts (localhost, 127.0.0.1, ::1) or with WithInsecureHTTP().
// Redirects are never followed, so credentials cannot leak to another origin.
client, err := proofchain.NewClient(
    "your-api-key",
    proofchain.WithBaseURL("https://api.proofchain.co.za"),
    proofchain.WithTimeout(30 * time.Second),
    proofchain.WithRetries(3),
)

// From environment variables (PROOFCHAIN_API_KEY, optional PROOFCHAIN_BASE_URL)
client, err := proofchain.NewClientFromEnv()

// Local development against a plaintext server on a non-loopback host
client, err := proofchain.NewClient("key", proofchain.WithBaseURL("http://10.0.0.5:8080"), proofchain.WithInsecureHTTP())
```

### API keys

```go
// Scopes are required and must not include "admin" or "*". Keys expire after
// 90 days unless ExpiresInDays is set.
days := 30
created, err := client.Tenant.CreateAPIKey(ctx, &proofchain.CreateAPIKeyRequest{
    Name:          "ingest-worker",
    Scopes:        []string{"events:write"},
    ExpiresInDays: &days,
    AllowedCIDRs:  []string{"10.0.0.0/8"},
})
// created.Key is shown once; store it in a secret manager. Never embed it in
// a browser or mobile bundle. fmt.Println(created) prints a redacted key.
```

## Context Support

All methods accept a `context.Context` for cancellation and timeouts:

```go
ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
defer cancel()

result, err := client.Documents.Attest(ctx, req)
```

## License

MIT License - see [LICENSE](LICENSE) for details.

## Support

- Documentation: https://proofchain.co.za/docs
- Email: support@proofchain.co.za
- GitHub Issues: https://github.com/proofchain/proofchain-go/issues
# proofchain-go
# proofchain-go
