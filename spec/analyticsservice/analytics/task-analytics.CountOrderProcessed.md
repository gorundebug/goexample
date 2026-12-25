# Task: `CountOrderProcessed`

> Rules: [`spec/rules.md`](../../rules.md)

Paths and commands below are relative to the generated project root.

| Field | Value |
|-------|-------|
| Language | `Go` |
| Kind | `process` |
| File | `analyticsservice/internal/functions/analytics/countorderprocessed.go` |
| Test | `analyticsservice/internal/functions/analytics/countorderprocessed_test.go` |
| Service | `Analytics Service` |


## Behaviour

Count successful and unsuccessful order result events once per event ID in a bounded window of the last 65536 distinct IDs per service instance, then return every event unchanged for acknowledgement.
This is local observability state; restart, rebalance to another instance or eviction may allow recounting.





## Stream types
- Input: `OrderProcessed` — `model_go/pkg/types/orderprocessed.go`
- Output: `OrderProcessed` — `model_go/pkg/types/orderprocessed.go`
- Error: `error`

## Checklist

- [x] Read `servicegen://semantics/operator-selection` for the `process` task before implementation
- [x] Read [`spec/rules.md`](../../rules.md), especially the `Go` section
- [x] Open `analyticsservice/internal/functions/analytics/countorderprocessed.go` and preserve its generated contract
- [x] Inspect input type `OrderProcessed` in `model_go/pkg/types/orderprocessed.go`
- [x] Inspect output type `OrderProcessed` in `model_go/pkg/types/orderprocessed.go`
- [x] Implement the Go function and propagate the received `context.Context`
- [x] Run `make test`
- [x] Implement meaningful assertions in `analyticsservice/internal/functions/analytics/countorderprocessed_test.go`
- [x] Re-read this checklist
- [x] Answer the current review units via `make architecture-check ARCHITECTURE_CHECK_ARGS="--review-queue --task analyticsservice/golang/analytics/CountOrderProcessed/operator"` and record answers through the checker (task ledger `review-analytics.CountOrderProcessed.md`, model ledgers per subject)
- [x] Append to `spec/progress.md`: `- [x] analyticsservice/analytics/task-analytics.CountOrderProcessed.md — CountOrderProcessed — Go — done`