# Task: `RouteAnalyticsResult`

> Rules: [`spec/rules.md`](../../rules.md)

Paths and commands below are relative to the generated project root.

| Field | Value |
|-------|-------|
| Language | `Go` |
| Kind | `case` |
| File | `analyticsservice/internal/functions/multijoinanalytics/routeanalyticsresult.go` |
| Test | `analyticsservice/internal/functions/multijoinanalytics/routeanalyticsresult_test.go` |
| Service | `Analytics Service` |


## Behaviour

Route analytics results with a total of at least 50 to the first branch and all others to the second branch.




## Stream types
- Input: `AnalyticsResult` — `analyticsservice/internal/types/analyticsresult.go`

## Checklist

- [x] Read `servicegen://semantics/operator-selection` for the `case` task before implementation
- [x] Read [`spec/rules.md`](../../rules.md), especially the `Go` section
- [x] Open `analyticsservice/internal/functions/multijoinanalytics/routeanalyticsresult.go` and preserve its generated contract
- [x] Inspect input type `AnalyticsResult` in `analyticsservice/internal/types/analyticsresult.go`
- [x] Implement `BuildSwitch` and its value-only selector; neither receives a per-message `context.Context`
- [x] Run `make test`
- [x] Find the existing tests of this function and of the code you change; update those whose behaviour changed and delete those of removed behaviour
- [x] Implement meaningful assertions in `analyticsservice/internal/functions/multijoinanalytics/routeanalyticsresult_test.go`; create another test file only when no existing one fits
- [x] If the function works with a database, broker, storage or another service, cover that with an integration test and run `make integration-test`
- [x] Re-read this checklist
- [x] Answer the current review units via `make architecture-check ARCHITECTURE_CHECK_ARGS="--review-queue --task analyticsservice/golang/multijoinanalytics/RouteAnalyticsResult/operator"` and record answers through the checker (task ledger `review-multijoinanalytics.RouteAnalyticsResult.md`, model ledgers per subject)
- [x] Append to `spec/progress.md`: `- [x] analyticsservice/multi_join_analytics/task-multijoinanalytics.RouteAnalyticsResult.md — RouteAnalyticsResult — Go — done`