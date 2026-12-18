# Task 22/26: `KeyShipmentsForMultiJoin`

> Rules: [`spec/rules.md`](../rules.md)

Paths and commands below are relative to the generated project root.

| Field | Value |
|-------|-------|
| Language | `Go` |
| Kind | `keyBy` |
| File | `analyticsservice/internal/functions/multijoinanalytics/keyshipmentsformultijoin.go` |
| Test | `analyticsservice/internal/functions/multijoinanalytics/keyshipmentsformultijoin_test.go` |
| Service | `Analytics Service` |


## Behaviour

Key the shipment analytics event for the multi-way join.




## Stream types
- Input: `AnalyticsEvent` — `analyticsservice/internal/types/analyticsevent.go`
- Output: `AnalyticsEvent` — `analyticsservice/internal/types/analyticsevent.go`
- Key: `string`

## Checklist

- [x] Read [`spec/rules.md`](../rules.md), especially the `Go` section
- [x] Open `analyticsservice/internal/functions/multijoinanalytics/keyshipmentsformultijoin.go` and preserve its generated contract
- [x] Inspect input type `AnalyticsEvent` in `analyticsservice/internal/types/analyticsevent.go`
- [x] Inspect output type `AnalyticsEvent` in `analyticsservice/internal/types/analyticsevent.go`
- [x] Implement the Go function and propagate the received `context.Context`
- [x] Run `make test`
- [x] Implement meaningful assertions in `analyticsservice/internal/functions/multijoinanalytics/keyshipmentsformultijoin_test.go`
- [x] Re-read this checklist
- [x] Append to `spec/progress.md`: `- [x] analyticsservice/task22.md — KeyShipmentsForMultiJoin — Go — done`