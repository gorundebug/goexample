# Task 16/26: `SubstreamAnalyticsResultSink`

> Rules: [`spec/rules.md`](../rules.md)

Paths and commands below are relative to the generated project root.

| Field | Value |
|-------|-------|
| Language | `Go` |
| Kind | `custom-sink` |
| File | `analyticsservice/internal/functions/endpoint/substreamanalyticsresultsink.go` |
| Service | `Analytics Service` |


## Behaviour

Validate the result returned by the service-local SubStream example.




## Stream types
- Input: `AnalyticsResult` — `analyticsservice/internal/types/analyticsresult.go`
- Output: `AnalyticsResult` — `analyticsservice/internal/types/analyticsresult.go`
- Error: `error`

## Checklist

- [x] Read [`spec/rules.md`](../rules.md), especially the `Go` section
- [x] Open `analyticsservice/internal/functions/endpoint/substreamanalyticsresultsink.go` and preserve its generated contract
- [x] Inspect input type `AnalyticsResult` in `analyticsservice/internal/types/analyticsresult.go`
- [x] Inspect output type `AnalyticsResult` in `analyticsservice/internal/types/analyticsresult.go`
- [x] Implement the Go function and propagate the received `context.Context`
- [x] Run `make test`
- [x] Re-read this checklist
- [x] Append to `spec/progress.md`: `- [x] analyticsservice/task16.md — SubstreamAnalyticsResultSink — Go — done`