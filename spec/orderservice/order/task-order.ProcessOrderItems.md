# Task: `ProcessOrderItems`

> Rules: [`spec/rules.md`](../../rules.md)

Paths and commands below are relative to the generated project root.

| Field | Value |
|-------|-------|
| Language | `Go` |
| Kind | `flatMap` |
| File | `orderservice/internal/functions/order/processorderitems.go` |
| Test | `orderservice/internal/functions/order/processorderitems_test.go` |
| Service | `Order Service` |


## Behaviour

Emit every order item independently for inventory processing.
Preserve each item's data and assign the parent order ID.





## Stream types
- Input: `Order` — `orderservice/internal/types/order.go`
- Output: `OrderItem` — `model_go/pkg/types/orderitem.go`

## Checklist

- [x] Read `servicegen://semantics/operator-selection` for the `flatMap` task before implementation
- [x] Read [`spec/rules.md`](../../rules.md), especially the `Go` section
- [x] Open `orderservice/internal/functions/order/processorderitems.go` and preserve its generated contract
- [x] Inspect input type `Order` in `orderservice/internal/types/order.go`
- [x] Inspect output type `OrderItem` in `model_go/pkg/types/orderitem.go`
- [x] Implement the Go function and propagate the received `context.Context`
- [x] Run `make test`
- [x] Find the existing tests of this function and of the code you change; update those whose behaviour changed and delete those of removed behaviour
- [x] Implement meaningful assertions in `orderservice/internal/functions/order/processorderitems_test.go`; create another test file only when no existing one fits
- [x] If the function works with a database, broker, storage or another service, cover that with an integration test and run `make integration-test`
- [x] Re-read this checklist
- [x] Answer the current review units via `make architecture-check ARCHITECTURE_CHECK_ARGS="--review-queue --task orderservice/golang/order/ProcessOrderItems/operator"` and record answers through the checker (task ledger `review-order.ProcessOrderItems.md`, model ledgers per subject)
- [x] Append to `spec/progress.md`: `- [x] orderservice/order/task-order.ProcessOrderItems.md — ProcessOrderItems — Go — done`