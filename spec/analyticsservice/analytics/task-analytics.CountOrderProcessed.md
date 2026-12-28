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

Count successful and unsuccessful order result events using the event ID to recognize redelivery, then return every event unchanged for acknowledgement.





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
- [x] Find the existing tests of this function and of the code you change; update those whose behaviour changed and delete those of removed behaviour
- [x] Implement meaningful assertions in `analyticsservice/internal/functions/analytics/countorderprocessed_test.go`; create another test file only when no existing one fits
- [x] If the function works with a database, broker, storage or another service, cover that with an integration test and run `make integration-test`
- [x] Re-read this checklist
- [x] Answer the current review units via `make architecture-check ARCHITECTURE_CHECK_ARGS="--review-queue --task analyticsservice/golang/analytics/CountOrderProcessed/operator"` and record answers through the checker (task ledger `review-analytics.CountOrderProcessed.md`, model ledgers per subject)
- [x] Append to `spec/progress.md`: `- [x] analyticsservice/analytics/task-analytics.CountOrderProcessed.md — CountOrderProcessed — Go — done`