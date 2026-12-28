# Task: `OrderProcessedEndpointSource`

> Rules: [`spec/rules.md`](../../rules.md)

Paths and commands below are relative to the generated project root.

| Field | Value |
|-------|-------|
| Language | `Go` |
| Kind | `kafka-source` |
| File | `analyticsservice/internal/functions/endpoint/orderprocessedendpointsource.go` |
| Service | `Analytics Service` |


## Behaviour

Exchange at-least-once OrderProcessed events keyed by order ID for partitioning. Include a stable event ID so consumers can recognize redelivery of the same result.
Producers include the final status, processing time, total and confirmed item counts, and a failure reason for unsuccessful orders.
Consumers decode the event and mark its Kafka message processed only after the pipeline handles it successfully.





## Stream types
- Emits into graph: `OrderProcessed` — `model_go/pkg/types/orderprocessed.go`
- Receives graph result: `OrderProcessed` — `model_go/pkg/types/orderprocessed.go`
- Error: `error`

## Checklist

- [x] Read `servicegen://authoring/endpoint-handlers` for the `kafka-source` task before implementation
- [x] Read [`spec/rules.md`](../../rules.md), especially the `Go` section
- [x] Open `analyticsservice/internal/functions/endpoint/orderprocessedendpointsource.go` and preserve its generated contract
- [x] Inspect emitted message type `OrderProcessed` in `model_go/pkg/types/orderprocessed.go`
- [x] Inspect graph result type `OrderProcessed` in `model_go/pkg/types/orderprocessed.go`
- [x] Implement the Go function and propagate the received `context.Context`
- [x] Run `make test`
- [x] Find the existing tests of this function and of the code you change; update those whose behaviour changed and delete those of removed behaviour
- [x] Implement meaningful assertions for this function in an existing test file that fits, or in a new one
- [x] If the function works with a database, broker, storage or another service, cover that with an integration test and run `make integration-test`
- [x] Re-read this checklist
- [x] Answer the current review units via `make architecture-check ARCHITECTURE_CHECK_ARGS="--review-queue --task analyticsservice/golang/endpoint/OrderProcessedEndpointSource/source"` and record answers through the checker (task ledger `review-endpoint.OrderProcessedEndpointSource.md`, model ledgers per subject)
- [x] Append to `spec/progress.md`: `- [x] analyticsservice/analytics/task-endpoint.OrderProcessedEndpointSource.md — OrderProcessedEndpointSource — Go — done`