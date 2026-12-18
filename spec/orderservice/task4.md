# Task 4/8: `MapOrderItemResultToOrderState`

> Rules: [`spec/rules.md`](../rules.md)

Paths and commands below are relative to the generated project root.

| Field | Value |
|-------|-------|
| Language | `Go` |
| Kind | `map` |
| File | `orderservice/internal/functions/order/maporderitemresulttoorderstate.go` |
| Test | `orderservice/internal/functions/order/maporderitemresulttoorderstate_test.go` |
| Service | `Order Service` |


## Behaviour

Produce an order result containing one inventory result and preserving its order ID.
Mark it CONFIRMED when the item was reserved; otherwise mark it PARTIALLY_CONFIRMED.
Record the time when this result is produced.





## Stream types
- Input: `OrderItemResult` — `model_go/pkg/types/orderitemresult.go`
- Output: `OrderState` — `orderservice/internal/types/orderstate.go`

## Checklist

- [x] Read [`spec/rules.md`](../rules.md), especially the `Go` section
- [x] Open `orderservice/internal/functions/order/maporderitemresulttoorderstate.go` and preserve its generated contract
- [x] Inspect input type `OrderItemResult` in `model_go/pkg/types/orderitemresult.go`
- [x] Inspect output type `OrderState` in `orderservice/internal/types/orderstate.go`
- [x] Implement the Go function and propagate the received `context.Context`
- [x] Run `make test`
- [x] Implement meaningful assertions in `orderservice/internal/functions/order/maporderitemresulttoorderstate_test.go`
- [x] Re-read this checklist
- [x] Append to `spec/progress.md`: `- [x] orderservice/task4.md — MapOrderItemResultToOrderState — Go — done`