# Task 1/26: `CountOrderProcessed`

> Rules: [`spec/rules.md`](../rules.md)

Paths and commands below are relative to the generated project root.

| Field | Value |
|-------|-------|
| Language | `Go` |
| Kind | `process` |
| File | `analyticsservice/internal/functions/analytics/countorderprocessed.go` |
| Test | `analyticsservice/internal/functions/analytics/countorderprocessed_test.go` |
| Service | `Analytics Service` |


## Behaviour

Count successful and unsuccessful orders independently, then return the event unchanged.





## Stream types
- Input: `OrderProcessed` — `model_go/pkg/types/orderprocessed.go`
- Output: `OrderProcessed` — `model_go/pkg/types/orderprocessed.go`
- Error: `error`

## Checklist

- [x] Read [`spec/rules.md`](../rules.md), especially the `Go` section
- [x] Open `analyticsservice/internal/functions/analytics/countorderprocessed.go` and preserve its generated contract
- [x] Inspect input type `OrderProcessed` in `model_go/pkg/types/orderprocessed.go`
- [x] Inspect output type `OrderProcessed` in `model_go/pkg/types/orderprocessed.go`
- [x] Implement the Go function and propagate the received `context.Context`
- [x] Run `make test`
- [x] Implement meaningful assertions in `analyticsservice/internal/functions/analytics/countorderprocessed_test.go`
- [x] Re-read this checklist
- [x] Append to `spec/progress.md`: `- [x] analyticsservice/task1.md — CountOrderProcessed — Go — done`