# Task: `ProcessOrderItemSink`

> Rules: [`spec/rules.md`](../../rules.md)

Paths and commands below are relative to the generated project root.

| Field | Value |
|-------|-------|
| Language | `Go` |
| Kind | `grpc-sink` |
| File | `orderservice/internal/functions/endpoint/processorderitemsink.go` |
| Test | `orderservice/internal/functions/endpoint/processorderitemsink_test.go` |
| Service | `Order Service` |


## Behaviour

Reserve inventory for one order item using its order ID, item ID, SKU, and quantity.
Return the available quantity, reservation outcome, and status. The caller combines this response with the original identity, requested quantity, and unit price.
If the inventory call fails, the caller returns a non-reserved PROCESSING_ERROR result with the failure message.




## External contract

| Field | Value |
|-------|-------|
| Format | `proto` |
| Source | `inventory_service_api/proto/inventoryserviceapi/processorderitem/processorderitem.proto` |
| Request | `ProcessOrderItemRequest` |
| Response | `ProcessOrderItemResponse` |


## Stream types
- Input: `OrderItem` — `model_go/pkg/types/orderitem.go`
- Output: `OrderItemResult` — `model_go/pkg/types/orderitemresult.go`
- Error: `OrderState` — `orderservice/internal/types/orderstate.go`

## Checklist

- [x] Read `servicegen://authoring/endpoint-handlers` for the `grpc-sink` task before implementation
- [x] Read [`spec/rules.md`](../../rules.md), especially the `Go` section
- [x] Open `orderservice/internal/functions/endpoint/processorderitemsink.go` and preserve its generated contract
- [x] Read `inventory_service_api/proto/inventoryserviceapi/processorderitem/processorderitem.proto`; change the source contract rather than generated bindings
- [x] Inspect input type `OrderItem` in `model_go/pkg/types/orderitem.go`
- [x] Inspect output type `OrderItemResult` in `model_go/pkg/types/orderitemresult.go`
- [x] Inspect error type `OrderState` in `orderservice/internal/types/orderstate.go`
- [x] Implement the Go function and propagate the received `context.Context`
- [x] Run `make test`
- [x] Find the existing tests of this function and of the code you change; update those whose behaviour changed and delete those of removed behaviour
- [ ] Implement meaningful assertions in `orderservice/internal/functions/endpoint/processorderitemsink_test.go`; create another test file only when no existing one fits
- [x] If the function works with a database, broker, storage or another service, cover that with an integration test and run `make integration-test`
- [x] Verify the endpoint/result lifecycle, including completion and error paths
- [x] Re-read this checklist
- [x] Answer the current review units via `make architecture-check ARCHITECTURE_CHECK_ARGS="--review-queue --task orderservice/golang/endpoint/ProcessOrderItemSink/sink"` and record answers through the checker (task ledger `review-endpoint.ProcessOrderItemSink.md`, model ledgers per subject)
- [x] Append to `spec/progress.md`: `- [x] orderservice/order/task-endpoint.ProcessOrderItemSink.md — ProcessOrderItemSink — Go — done`