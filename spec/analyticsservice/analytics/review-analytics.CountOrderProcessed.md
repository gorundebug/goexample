# Review: CountOrderProcessed

| Field | Value |
|-------|-------|
| Task | `task-analytics.CountOrderProcessed.md` |
| Subject | `analyticsservice/internal/functions/analytics/countorderprocessed.go` |
| Identity | `analyticsservice/golang/analytics/CountOrderProcessed/operator` |

- [x] SA-MAKER-003 — ok — `analyticsservice/internal/functions/analytics/countorderprocessed.go:36` "func MakeCountOrderProcessed(ctx context.Context, cfg *runtimecfg.ProcessStreamConfig, env environment.ServiceEnvironment, _ *CountOrderProcessedDependencies) (*CountOrderProcessed, error) {" / `analyticsservice/internal/functions/analytics/countorderprocessed.go:34` "type CountOrderProcessedDependencies struct{}" / `analyticsservice/internal/functions/analytics/countorderprocessed.go:43` "return &CountOrderProcessed{" — `subject:29f9bcdaf034 rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `analyticsservice/internal/functions/analytics/countorderprocessed.go:36` "func MakeCountOrderProcessed(ctx context.Context, cfg *runtimecfg.ProcessStreamConfig, env environment.ServiceEnvironment, _ *CountOrderProcessedDependencies) (*CountOrderProcessed, error) {" / `analyticsservice/internal/app/makers.generated.go:74` "return analytics.MakeCountOrderProcessed(ctx, cfg, env, nil)" — `subject:29f9bcdaf034 rule:dbc8eaff63e2`
