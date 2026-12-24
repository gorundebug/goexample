# Task: `AnalyticsScheduleSource`

> Rules: [`spec/rules.md`](../../rules.md)

Paths and commands below are relative to the generated project root.

| Field | Value |
|-------|-------|
| Language | `Go` |
| Kind | `schedule-source` |
| File | `analyticsservice/internal/functions/cron/analyticsschedulesource.go` |
| Service | `Analytics Service` |


## Behaviour

Create an analytics job message identifying the local scheduled firing.





## Stream types
- Emits into graph: `string`
- Error: `error`

## Checklist

- [x] Read `servicegen://semantics/local-scheduling` for the `schedule-source` task before implementation
- [x] Read [`spec/rules.md`](../../rules.md), especially the `Go` section
- [x] Open `analyticsservice/internal/functions/cron/analyticsschedulesource.go` and preserve its generated contract
- [x] Implement the Go function and propagate the received `context.Context`
- [x] Run `make test`
- [x] Re-read this checklist
- [x] Answer the current review units via `make architecture-check ARCHITECTURE_CHECK_ARGS="--review-queue --task analyticsservice/golang/cron/AnalyticsScheduleSource/source"` and record answers through the checker (task ledger `review-cron.AnalyticsScheduleSource.md`, model ledgers per subject)
- [x] Append to `spec/progress.md`: `- [x] analyticsservice/analytics_schedule/task-cron.AnalyticsScheduleSource.md — AnalyticsScheduleSource — Go — done`