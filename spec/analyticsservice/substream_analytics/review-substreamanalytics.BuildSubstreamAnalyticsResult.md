# Review: BuildSubstreamAnalyticsResult

| Field | Value |
|-------|-------|
| Task | `task-substreamanalytics.BuildSubstreamAnalyticsResult.md` |
| Subject | `analyticsservice/internal/functions/substreamanalytics/buildsubstreamanalyticsresult.go` |
| Identity | `analyticsservice/golang/substreamanalytics/BuildSubstreamAnalyticsResult/operator` |

- [x] SA-MAKER-003 — ok — `analyticsservice/internal/functions/substreamanalytics/buildsubstreamanalyticsresult.go:32` "func MakeBuildSubstreamAnalyticsResult(ctx context.Context, cfg *runtimecfg.MapStreamConfig, env environment.ServiceEnvironment, _ *BuildSubstreamAnalyticsResultDependencies) (*BuildSubstreamAnalyticsResult, error) {" / `analyticsservice/internal/functions/substreamanalytics/buildsubstreamanalyticsresult.go:30` "type BuildSubstreamAnalyticsResultDependencies struct{}" / `analyticsservice/internal/functions/substreamanalytics/buildsubstreamanalyticsresult.go:33` "return &BuildSubstreamAnalyticsResult{}, nil" — `subject:3cf1dc5995d9 rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `analyticsservice/internal/functions/substreamanalytics/buildsubstreamanalyticsresult.go:32` "func MakeBuildSubstreamAnalyticsResult(ctx context.Context, cfg *runtimecfg.MapStreamConfig, env environment.ServiceEnvironment, _ *BuildSubstreamAnalyticsResultDependencies) (*BuildSubstreamAnalyticsResult, error) {" / `analyticsservice/internal/app/makers.generated.go:178` "return substreamanalytics.MakeBuildSubstreamAnalyticsResult(ctx, cfg, env, nil)" — `subject:3cf1dc5995d9 rule:dbc8eaff63e2`
