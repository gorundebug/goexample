# Task: `CompleteCycleAnalytics`

> Rules: [`spec/rules.md`](../../rules.md)

Paths and commands below are relative to the generated project root.

| Field | Value |
|-------|-------|
| Language | `Go` |
| Kind | `filter` |
| File | `analyticsservice/internal/functions/cycleanalytics/completecycleanalytics.go` |
| Test | `analyticsservice/internal/functions/cycleanalytics/completecycleanalytics_test.go` |
| Service | `Analytics Service` |


## Behaviour

Keep the terminal analytics event once its cycle counter reaches three.




## Stream types
- Input: `AnalyticsEvent` — `analyticsservice/internal/types/analyticsevent.go`

## Checklist

- [x] Read `servicegen://semantics/operator-selection` for the `filter` task before implementation
- [x] Read [`spec/rules.md`](../../rules.md), especially the `Go` section
- [x] Open `analyticsservice/internal/functions/cycleanalytics/completecycleanalytics.go` and preserve its generated contract
- [x] Inspect input type `AnalyticsEvent` in `analyticsservice/internal/types/analyticsevent.go`
- [x] Implement the Go function and propagate the received `context.Context`
- [x] Run `make test`
- [x] Find the existing tests of this function and of the code you change; update those whose behaviour changed and delete those of removed behaviour
- [x] Implement meaningful assertions in `analyticsservice/internal/functions/cycleanalytics/completecycleanalytics_test.go`; create another test file only when no existing one fits
- [x] If the function works with a database, broker, storage or another service, cover that with an integration test and run `make integration-test`
- [x] Re-read this checklist
- [x] Answer the current review units via `make architecture-check ARCHITECTURE_CHECK_ARGS="--review-queue --task analyticsservice/golang/cycleanalytics/CompleteCycleAnalytics/operator"` and record answers through the checker (task ledger `review-cycleanalytics.CompleteCycleAnalytics.md`, model ledgers per subject)
- [x] Append to `spec/progress.md`: `- [x] analyticsservice/cycle_analytics/task-cycleanalytics.CompleteCycleAnalytics.md — CompleteCycleAnalytics — Go — done`