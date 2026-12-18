# Task 3/3: `GetInventoryItemError`

> Rules: [`spec/rules.md`](../rules.md)

Paths and commands below are relative to the generated project root.

| Field | Value |
|-------|-------|
| Language | `Go` |
| Kind | `map` |
| File | `inventoryservice/internal/functions/inventoryItem/getinventoryitemerror.go` |
| Test | `inventoryservice/internal/functions/inventoryItem/getinventoryitemerror_test.go` |
| Service | `Inventory Service` |


## Behaviour

When inventory processing fails, return an OUT_OF_STOCK result with the available quantity reported by the inventory check.
Preserve the order and item identity, requested quantity, unit price, and failure message.





## Stream types
- Input: `InventoryFailure` — `inventoryservice/internal/types/inventoryfailure.go`
- Output: `OrderItemResult` — `model_go/pkg/types/orderitemresult.go`

## Checklist

- [x] Read [`spec/rules.md`](../rules.md), especially the `Go` section
- [x] Open `inventoryservice/internal/functions/inventoryItem/getinventoryitemerror.go` and preserve its generated contract
- [x] Inspect input type `InventoryFailure` in `inventoryservice/internal/types/inventoryfailure.go`
- [x] Inspect output type `OrderItemResult` in `model_go/pkg/types/orderitemresult.go`
- [x] Implement the Go function and propagate the received `context.Context`
- [x] Run `make test`
- [x] Implement meaningful assertions in `inventoryservice/internal/functions/inventoryItem/getinventoryitemerror_test.go`
- [x] Re-read this checklist
- [x] Append to `spec/progress.md`: `- [x] inventoryservice/task3.md — GetInventoryItemError — Go — done`