# Review: AdvanceCycleAnalytics

| Field | Value |
|-------|-------|
| Task | `task-cycleanalytics.AdvanceCycleAnalytics.md` |
| Subject | `analyticsservice/internal/functions/cycleanalytics/advancecycleanalytics.go` |
| Identity | `analyticsservice/golang/cycleanalytics/AdvanceCycleAnalytics/operator` |

- [x] SA-MAKER-003 — ok — `analyticsservice/internal/functions/cycleanalytics/advancecycleanalytics.go:30` "func MakeAdvanceCycleAnalytics(ctx context.Context, cfg *runtimecfg.MapStreamConfig, env environment.ServiceEnvironment, _ *AdvanceCycleAnalyticsDependencies) (*AdvanceCycleAnalytics, error) {" / `analyticsservice/internal/functions/cycleanalytics/advancecycleanalytics.go:28` "type AdvanceCycleAnalyticsDependencies struct{}" / `analyticsservice/internal/functions/cycleanalytics/advancecycleanalytics.go:31` "return &AdvanceCycleAnalytics{}, nil" — `subject:e0f917557df0 rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `analyticsservice/internal/functions/cycleanalytics/advancecycleanalytics.go:30` "func MakeAdvanceCycleAnalytics(ctx context.Context, cfg *runtimecfg.MapStreamConfig, env environment.ServiceEnvironment, _ *AdvanceCycleAnalyticsDependencies) (*AdvanceCycleAnalytics, error) {" / `analyticsservice/internal/app/makers.generated.go:146` "return cycleanalytics.MakeAdvanceCycleAnalytics(ctx, cfg, env, nil)" — `subject:e0f917557df0 rule:dbc8eaff63e2`
