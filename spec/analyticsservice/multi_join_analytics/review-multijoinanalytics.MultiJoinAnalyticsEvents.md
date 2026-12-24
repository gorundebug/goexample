# Review: MultiJoinAnalyticsEvents

| Field | Value |
|-------|-------|
| Task | `task-multijoinanalytics.MultiJoinAnalyticsEvents.md` |
| Subject | `analyticsservice/internal/functions/multijoinanalytics/multijoinanalyticsevents.go` |
| Identity | `analyticsservice/golang/multijoinanalytics/MultiJoinAnalyticsEvents/operator` |

- [x] SA-MAKER-003 — ok — `analyticsservice/internal/functions/multijoinanalytics/multijoinanalyticsevents.go:45` "func MakeMultiJoinAnalyticsEvents(ctx context.Context, cfg *runtimecfg.MultiJoinStreamConfig, env environment.ServiceEnvironment, _ *MultiJoinAnalyticsEventsDependencies) (*MultiJoinAnalyticsEvents, error) {" / `analyticsservice/internal/functions/multijoinanalytics/multijoinanalyticsevents.go:43` "type MultiJoinAnalyticsEventsDependencies struct{}" / `analyticsservice/internal/functions/multijoinanalytics/multijoinanalyticsevents.go:46` "return &MultiJoinAnalyticsEvents{}, nil" — `subject:8f93d9f74d7b rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `analyticsservice/internal/functions/multijoinanalytics/multijoinanalyticsevents.go:45` "func MakeMultiJoinAnalyticsEvents(ctx context.Context, cfg *runtimecfg.MultiJoinStreamConfig, env environment.ServiceEnvironment, _ *MultiJoinAnalyticsEventsDependencies) (*MultiJoinAnalyticsEvents, error) {" / `analyticsservice/internal/app/makers.generated.go:130` "return multijoinanalytics.MakeMultiJoinAnalyticsEvents(ctx, cfg, env, nil)" — `subject:8f93d9f74d7b rule:dbc8eaff63e2`
