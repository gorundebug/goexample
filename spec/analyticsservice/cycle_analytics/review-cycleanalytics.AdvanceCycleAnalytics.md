# Review: AdvanceCycleAnalytics

| Field | Value |
|-------|-------|
| Task | `task-cycleanalytics.AdvanceCycleAnalytics.md` |
| Subject | `analyticsservice/internal/functions/cycleanalytics/advancecycleanalytics.go` |
| Identity | `analyticsservice/golang/cycleanalytics/AdvanceCycleAnalytics/operator` |

- [x] SA-MAKER-003 — ok — `analyticsservice/internal/functions/cycleanalytics/advancecycleanalytics.go:34` "func MakeAdvanceCycleAnalytics(ctx context.Context, cfg *runtimecfg.MapStreamConfig, env environment.ServiceEnvironment, _ *AdvanceCycleAnalyticsDependencies) (*AdvanceCycleAnalytics, error) {" / `analyticsservice/internal/functions/cycleanalytics/advancecycleanalytics.go:29` "type AdvanceCycleAnalyticsDependencies struct{}" / `analyticsservice/internal/functions/cycleanalytics/advancecycleanalytics.go:35` "return &AdvanceCycleAnalytics{}, nil" — `subject:bdca2e8d665f rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `analyticsservice/internal/functions/cycleanalytics/advancecycleanalytics.go:34` "func MakeAdvanceCycleAnalytics(ctx context.Context, cfg *runtimecfg.MapStreamConfig, env environment.ServiceEnvironment, _ *AdvanceCycleAnalyticsDependencies) (*AdvanceCycleAnalytics, error) {" / `analyticsservice/internal/app/makers.generated.go:146` "return cycleanalytics.MakeAdvanceCycleAnalytics(ctx, cfg, env, nil)" — `subject:bdca2e8d665f rule:dbc8eaff63e2`
- [x] SA-TEST-001 — ok — `analyticsservice/internal/functions/cycleanalytics/advancecycleanalytics_test.go:26` "assert.Equal(t, 1, value.Value)" — "advancecycleanalytics_test.go — current: checks the incremented copy and that the input value is not modified." — `subject:cfc34611988b rule:0216d2d38799`
- [x] SA-TASK-006 — ok — `analyticsservice/internal/functions/cycleanalytics/advancecycleanalytics.go:23` "next := *value" / `analyticsservice/internal/functions/cycleanalytics/advancecycleanalytics.go:24` "next.Value++" — "Nothing described is missing: a copy keeps the key and kind, the input is not modified." — `subject:51c79cd5a19b rule:c2d8f85e0cd8`
