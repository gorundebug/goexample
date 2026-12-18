# Task 19/26: `KeyPaymentsForJoin`

> Rules: [`spec/rules.md`](../rules.md)

Paths and commands below are relative to the generated project root.

| Field | Value |
|-------|-------|
| Language | `Go` |
| Kind | `keyBy` |
| File | `analyticsservice/internal/functions/joinanalytics/keypaymentsforjoin.go` |
| Test | `analyticsservice/internal/functions/joinanalytics/keypaymentsforjoin_test.go` |
| Service | `Analytics Service` |


## Behaviour

Key the payment analytics event by correlation key.




## Stream types
- Input: `AnalyticsEvent` — `analyticsservice/internal/types/analyticsevent.go`
- Output: `AnalyticsEvent` — `analyticsservice/internal/types/analyticsevent.go`
- Key: `string`

## Checklist

- [x] Read [`spec/rules.md`](../rules.md), especially the `Go` section
- [x] Open `analyticsservice/internal/functions/joinanalytics/keypaymentsforjoin.go` and preserve its generated contract
- [x] Inspect input type `AnalyticsEvent` in `analyticsservice/internal/types/analyticsevent.go`
- [x] Inspect output type `AnalyticsEvent` in `analyticsservice/internal/types/analyticsevent.go`
- [x] Implement the Go function and propagate the received `context.Context`
- [x] Run `make test`
- [x] Implement meaningful assertions in `analyticsservice/internal/functions/joinanalytics/keypaymentsforjoin_test.go`
- [x] Re-read this checklist
- [x] Append to `spec/progress.md`: `- [x] analyticsservice/task19.md — KeyPaymentsForJoin — Go — done`