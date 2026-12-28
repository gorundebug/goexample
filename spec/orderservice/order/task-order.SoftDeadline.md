# Task: `SoftDeadline`

> Rules: [`spec/rules.md`](../../rules.md)

Paths and commands below are relative to the generated project root.

| Field | Value |
|-------|-------|
| Language | `Go` |
| Kind | `delay` |
| File | `orderservice/internal/functions/order/softdeadline.go` |
| Test | `orderservice/internal/functions/order/softdeadline_test.go` |
| Service | `Order Service` |


## Behaviour

Trigger the timeout branch shortly before the request deadline, leaving the configured duration to assemble a response.
When no request deadline exists, use the configured duration itself. Never wait past an existing deadline.





## Stream types
- Input: `Order` — `orderservice/internal/types/order.go`
- Output: `Order` — `orderservice/internal/types/order.go`

## Checklist

- [x] Read `servicegen://semantics/operator-selection` for the `delay` task before implementation
- [x] Read [`spec/rules.md`](../../rules.md), especially the `Go` section
- [x] Open `orderservice/internal/functions/order/softdeadline.go` and preserve its generated contract
- [x] Inspect input type `Order` in `orderservice/internal/types/order.go`
- [x] Inspect output type `Order` in `orderservice/internal/types/order.go`
- [x] Implement the Go function and propagate the received `context.Context`
- [x] Run `make test`
- [x] Find the existing tests of this function and of the code you change; update those whose behaviour changed and delete those of removed behaviour
- [x] Implement meaningful assertions in `orderservice/internal/functions/order/softdeadline_test.go`; create another test file only when no existing one fits
- [x] If the function works with a database, broker, storage or another service, cover that with an integration test and run `make integration-test`
- [x] Re-read this checklist
- [x] Answer the current review units via `make architecture-check ARCHITECTURE_CHECK_ARGS="--review-queue --task orderservice/golang/order/SoftDeadline/operator"` and record answers through the checker (task ledger `review-order.SoftDeadline.md`, model ledgers per subject)
- [x] Append to `spec/progress.md`: `- [x] orderservice/order/task-order.SoftDeadline.md — SoftDeadline — Go — done`