# Review: BuildSubstreamAnalyticsResult

| Field | Value |
|-------|-------|
| Task | `task-substreamanalytics.BuildSubstreamAnalyticsResult.md` |
| Subject | `analyticsservice/internal/functions/substreamanalytics/buildsubstreamanalyticsresult.go` |
| Identity | `analyticsservice/golang/substreamanalytics/BuildSubstreamAnalyticsResult/operator` |

- [x] SA-MAKER-003 — ok — `analyticsservice/internal/functions/substreamanalytics/buildsubstreamanalyticsresult.go:36` "func MakeBuildSubstreamAnalyticsResult(ctx context.Context, cfg *runtimecfg.MapStreamConfig, env environment.ServiceEnvironment, _ *BuildSubstreamAnalyticsResultDependencies) (*BuildSubstreamAnalyticsResult, error) {" / `analyticsservice/internal/functions/substreamanalytics/buildsubstreamanalyticsresult.go:31` "type BuildSubstreamAnalyticsResultDependencies struct{}" / `analyticsservice/internal/functions/substreamanalytics/buildsubstreamanalyticsresult.go:37` "return &BuildSubstreamAnalyticsResult{}, nil" — `subject:c0c8521ec370 rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `analyticsservice/internal/functions/substreamanalytics/buildsubstreamanalyticsresult.go:36` "func MakeBuildSubstreamAnalyticsResult(ctx context.Context, cfg *runtimecfg.MapStreamConfig, env environment.ServiceEnvironment, _ *BuildSubstreamAnalyticsResultDependencies) (*BuildSubstreamAnalyticsResult, error) {" / `analyticsservice/internal/app/makers.generated.go:178` "return substreamanalytics.MakeBuildSubstreamAnalyticsResult(ctx, cfg, env, nil)" — `subject:c0c8521ec370 rule:dbc8eaff63e2`
- [x] SA-TEST-001 — ok — `analyticsservice/internal/functions/substreamanalytics/buildsubstreamanalyticsresult_test.go:23` "require.Equal(t, 7, value.Value)" — "buildsubstreamanalyticsresult_test.go — current: checks the doubled total, kind and key and that the input is not modified." — `subject:991cd027ee85 rule:0216d2d38799`
- [x] SA-TASK-006 — ok — `analyticsservice/internal/functions/substreamanalytics/buildsubstreamanalyticsresult.go:24` "Key:   value.Key," / `analyticsservice/internal/functions/substreamanalytics/buildsubstreamanalyticsresult.go:25` "Total: value.Value * 2," — "Nothing described is missing: the key is kept and the total is doubled." — `subject:5c48d221c0b0 rule:c2d8f85e0cd8`
