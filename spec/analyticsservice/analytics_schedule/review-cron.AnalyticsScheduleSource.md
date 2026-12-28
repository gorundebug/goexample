# Review: AnalyticsScheduleSource

| Field | Value |
|-------|-------|
| Task | `task-cron.AnalyticsScheduleSource.md` |
| Subject | `analyticsservice/internal/functions/cron/analyticsschedulesource.go` |
| Identity | `analyticsservice/golang/cron/AnalyticsScheduleSource/source` |

- [x] SA-MAKER-003 — ok — `analyticsservice/internal/functions/cron/analyticsschedulesource.go:68` "func MakeAnalyticsScheduleSource(" / `analyticsservice/internal/functions/cron/analyticsschedulesource.go:65` "type AnalyticsScheduleSourceDependencies struct{}" / `analyticsservice/internal/functions/cron/analyticsschedulesource.go:73` "return &AnalyticsScheduleSource{}, nil" — `subject:a6412cebd696 rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `analyticsservice/internal/functions/cron/analyticsschedulesource.go:68` "func MakeAnalyticsScheduleSource(" / `analyticsservice/internal/app/makers.generated.go:195` "return cron.MakeAnalyticsScheduleSource(ctx, cfg, env, nil)" — `subject:a6412cebd696 rule:dbc8eaff63e2`
- [x] SA-TASK-006 — ok — `analyticsservice/internal/functions/cron/analyticsschedulesource.go:50` "\"analytics:\"+trigger.ScheduleID+\":\"+trigger.TriggerID" — "Nothing described is missing: the three parts are joined by colons." — `subject:0fc04e31edce rule:c2d8f85e0cd8`
