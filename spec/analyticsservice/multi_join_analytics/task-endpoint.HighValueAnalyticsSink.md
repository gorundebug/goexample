# Task: `HighValueAnalyticsSink`

> Rules: [`spec/rules.md`](../../rules.md)

Paths and commands below are relative to the generated project root.

| Field | Value |
|-------|-------|
| Language | `Go` |
| Kind | `custom-sink` |
| File | `analyticsservice/internal/functions/endpoint/highvalueanalyticssink.go` |
| Service | `Analytics Service` |


## Behaviour

Validate analytics results routed to the high-value Case branch.




## Stream types
- Input: `AnalyticsResult` — `analyticsservice/internal/types/analyticsresult.go`
- Output: `AnalyticsResult` — `analyticsservice/internal/types/analyticsresult.go`
- Error: `error`

## Checklist

- [x] Read `servicegen://authoring/endpoint-handlers` for the `custom-sink` task before implementation
- [x] Read [`spec/rules.md`](../../rules.md), especially the `Go` section
- [x] Open `analyticsservice/internal/functions/endpoint/highvalueanalyticssink.go` and preserve its generated contract
- [x] Inspect input type `AnalyticsResult` in `analyticsservice/internal/types/analyticsresult.go`
- [x] Inspect output type `AnalyticsResult` in `analyticsservice/internal/types/analyticsresult.go`
- [x] Implement the Go function and propagate the received `context.Context`
- [x] Run `make test`
- [x] Re-read this checklist
- [x] Answer the current review units via `make architecture-check ARCHITECTURE_CHECK_ARGS="--review-queue --task analyticsservice/golang/endpoint/HighValueAnalyticsSink/sink"` and record answers through the checker (task ledger `review-endpoint.HighValueAnalyticsSink.md`, model ledgers per subject)
- [x] Append to `spec/progress.md`: `- [x] analyticsservice/multi_join_analytics/task-endpoint.HighValueAnalyticsSink.md — HighValueAnalyticsSink — Go — done`