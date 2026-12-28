# Task: `MultiJoinAnalyticsEvents`

> Rules: [`spec/rules.md`](../../rules.md)

Paths and commands below are relative to the generated project root.

| Field | Value |
|-------|-------|
| Language | `Go` |
| Kind | `multiJoin` |
| File | `analyticsservice/internal/functions/multijoinanalytics/multijoinanalyticsevents.go` |
| Test | `analyticsservice/internal/functions/multijoinanalytics/multijoinanalyticsevents_test.go` |
| Service | `Analytics Service` |


## Behaviour

Combine matching order, payment, and shipment analytics events.




## Stream types
- Input: `AnalyticsEvent` — `analyticsservice/internal/types/analyticsevent.go`
- Input: `AnalyticsEvent` — `analyticsservice/internal/types/analyticsevent.go`
- Input: `AnalyticsEvent` — `analyticsservice/internal/types/analyticsevent.go`
- Output: `AnalyticsResult` — `analyticsservice/internal/types/analyticsresult.go`
- Key: `string`

## Checklist

- [x] Read `servicegen://semantics/operator-selection` for the `multiJoin` task before implementation
- [x] Read [`spec/rules.md`](../../rules.md), especially the `Go` section
- [x] Open `analyticsservice/internal/functions/multijoinanalytics/multijoinanalyticsevents.go` and preserve its generated contract
- [x] Inspect input type `AnalyticsEvent` in `analyticsservice/internal/types/analyticsevent.go`
- [x] Inspect input type `AnalyticsEvent` in `analyticsservice/internal/types/analyticsevent.go`
- [x] Inspect input type `AnalyticsEvent` in `analyticsservice/internal/types/analyticsevent.go`
- [x] Inspect output type `AnalyticsResult` in `analyticsservice/internal/types/analyticsresult.go`
- [x] Implement the Go function and propagate the received `context.Context`
- [x] Run `make test`
- [x] Find the existing tests of this function and of the code you change; update those whose behaviour changed and delete those of removed behaviour
- [x] Implement meaningful assertions in `analyticsservice/internal/functions/multijoinanalytics/multijoinanalyticsevents_test.go`; create another test file only when no existing one fits
- [x] If the function works with a database, broker, storage or another service, cover that with an integration test and run `make integration-test`
- [x] Re-read this checklist
- [x] Answer the current review units via `make architecture-check ARCHITECTURE_CHECK_ARGS="--review-queue --task analyticsservice/golang/multijoinanalytics/MultiJoinAnalyticsEvents/operator"` and record answers through the checker (task ledger `review-multijoinanalytics.MultiJoinAnalyticsEvents.md`, model ledgers per subject)
- [x] Append to `spec/progress.md`: `- [x] analyticsservice/multi_join_analytics/task-multijoinanalytics.MultiJoinAnalyticsEvents.md — MultiJoinAnalyticsEvents — Go — done`