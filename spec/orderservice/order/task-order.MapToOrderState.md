# Task: `MapToOrderState`

> Rules: [`spec/rules.md`](../../rules.md)

Paths and commands below are relative to the generated project root.

| Field | Value |
|-------|-------|
| Language | `Go` |
| Kind | `map` |
| File | `orderservice/internal/functions/order/maptoorderstate.go` |
| Test | `orderservice/internal/functions/order/maptoorderstate_test.go` |
| Service | `Order Service` |


## Behaviour

Produce a TIMED_OUT order result that preserves the order ID and submitted total.
Do not add item results at this stage; results received before the timeout are included in the final response.
Record the time when this result is produced.





## Stream types
- Input: `Order` — `orderservice/internal/types/order.go`
- Output: `OrderState` — `orderservice/internal/types/orderstate.go`

## Checklist

- [x] Read `servicegen://semantics/operator-selection` for the `map` task before implementation
- [x] Read [`spec/rules.md`](../../rules.md), especially the `Go` section
- [x] Open `orderservice/internal/functions/order/maptoorderstate.go` and preserve its generated contract
- [x] Inspect input type `Order` in `orderservice/internal/types/order.go`
- [x] Inspect output type `OrderState` in `orderservice/internal/types/orderstate.go`
- [x] Implement the Go function and propagate the received `context.Context`
- [x] Run `make test`
- [x] Find the existing tests of this function and of the code you change; update those whose behaviour changed and delete those of removed behaviour
- [x] Implement meaningful assertions in `orderservice/internal/functions/order/maptoorderstate_test.go`; create another test file only when no existing one fits
- [x] If the function works with a database, broker, storage or another service, cover that with an integration test and run `make integration-test`
- [x] Re-read this checklist
- [x] Answer the current review units via `make architecture-check ARCHITECTURE_CHECK_ARGS="--review-queue --task orderservice/golang/order/MapToOrderState/operator"` and record answers through the checker (task ledger `review-order.MapToOrderState.md`, model ledgers per subject)
- [x] Append to `spec/progress.md`: `- [x] orderservice/order/task-order.MapToOrderState.md — MapToOrderState — Go — done`