# Task: `AnalyticsShipmentsSource`

> Rules: [`spec/rules.md`](../../rules.md)

Paths and commands below are relative to the generated project root.

| Field | Value |
|-------|-------|
| Language | `Go` |
| Kind | `custom-source` |
| File | `analyticsservice/internal/functions/endpoint/analyticsshipmentssource.go` |
| Service | `Analytics Service` |


## Behaviour

Produce a deterministic shipment analytics event for the canonical multi-way join example.




## Stream types
- Emits into graph: `AnalyticsEvent` — `analyticsservice/internal/types/analyticsevent.go`
- Error: `error`

## Checklist

- [x] Read `servicegen://authoring/endpoint-handlers` for the `custom-source` task before implementation
- [x] Read [`spec/rules.md`](../../rules.md), especially the `Go` section
- [x] Open `analyticsservice/internal/functions/endpoint/analyticsshipmentssource.go` and preserve its generated contract
- [x] Inspect emitted message type `AnalyticsEvent` in `analyticsservice/internal/types/analyticsevent.go`
- [x] Implement the Go function and propagate the received `context.Context`
- [x] Run `make test`
- [x] Re-read this checklist
- [x] Answer the current review units via `make architecture-check ARCHITECTURE_CHECK_ARGS="--review-queue --task analyticsservice/golang/endpoint/AnalyticsShipmentsSource/source"` and record answers through the checker (task ledger `review-endpoint.AnalyticsShipmentsSource.md`, model ledgers per subject)
- [x] Append to `spec/progress.md`: `- [x] analyticsservice/analytics_sources/task-endpoint.AnalyticsShipmentsSource.md — AnalyticsShipmentsSource — Go — done`