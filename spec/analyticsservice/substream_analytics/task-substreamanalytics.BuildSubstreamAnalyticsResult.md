# Task: `BuildSubstreamAnalyticsResult`

> Rules: [`spec/rules.md`](../../rules.md)

Paths and commands below are relative to the generated project root.

| Field | Value |
|-------|-------|
| Language | `Go` |
| Kind | `map` |
| File | `analyticsservice/internal/functions/substreamanalytics/buildsubstreamanalyticsresult.go` |
| Test | `analyticsservice/internal/functions/substreamanalytics/buildsubstreamanalyticsresult_test.go` |
| Service | `Analytics Service` |


## Behaviour

Transform one callable SubStream input into its analytics result.




## Stream types
- Input: `AnalyticsEvent` — `analyticsservice/internal/types/analyticsevent.go`
- Output: `AnalyticsResult` — `analyticsservice/internal/types/analyticsresult.go`

## Checklist

- [x] Read `servicegen://semantics/operator-selection` for the `map` task before implementation
- [x] Read [`spec/rules.md`](../../rules.md), especially the `Go` section
- [x] Open `analyticsservice/internal/functions/substreamanalytics/buildsubstreamanalyticsresult.go` and preserve its generated contract
- [x] Inspect input type `AnalyticsEvent` in `analyticsservice/internal/types/analyticsevent.go`
- [x] Inspect output type `AnalyticsResult` in `analyticsservice/internal/types/analyticsresult.go`
- [x] Implement the Go function and propagate the received `context.Context`
- [x] Run `make test`
- [x] Implement meaningful assertions in `analyticsservice/internal/functions/substreamanalytics/buildsubstreamanalyticsresult_test.go`
- [x] Re-read this checklist
- [x] Answer the current review units via `make architecture-check ARCHITECTURE_CHECK_ARGS="--review-queue --task analyticsservice/golang/substreamanalytics/BuildSubstreamAnalyticsResult/operator"` and record answers through the checker (task ledger `review-substreamanalytics.BuildSubstreamAnalyticsResult.md`, model ledgers per subject)
- [x] Append to `spec/progress.md`: `- [x] analyticsservice/substream_analytics/task-substreamanalytics.BuildSubstreamAnalyticsResult.md — BuildSubstreamAnalyticsResult — Go — done`