# Review: CycleAnalyticsInputSource

| Field | Value |
|-------|-------|
| Task | `task-endpoint.CycleAnalyticsInputSource.md` |
| Subject | `analyticsservice/internal/functions/endpoint/cycleanalyticsinputsource.go` |
| Identity | `analyticsservice/golang/endpoint/CycleAnalyticsInputSource/source` |

- [x] SA-MAKER-003 — ok — `analyticsservice/internal/functions/endpoint/cycleanalyticsinputsource.go:103` "func MakeCycleAnalyticsInputSource(ctx context.Context, cfg *runtimecfg.CustomEndpointConfig, env environment.ServiceEnvironment, _ *CycleAnalyticsInputSourceDependencies) (*CycleAnalyticsInputSource, error) {" / `analyticsservice/internal/functions/endpoint/cycleanalyticsinputsource.go:96` "type CycleAnalyticsInputSourceDependencies struct{}" / `analyticsservice/internal/functions/endpoint/cycleanalyticsinputsource.go:104` "return &CycleAnalyticsInputSource{}, nil" — `subject:5bd409f67e5f rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `analyticsservice/internal/functions/endpoint/cycleanalyticsinputsource.go:103` "func MakeCycleAnalyticsInputSource(ctx context.Context, cfg *runtimecfg.CustomEndpointConfig, env environment.ServiceEnvironment, _ *CycleAnalyticsInputSourceDependencies) (*CycleAnalyticsInputSource, error) {" / `analyticsservice/internal/app/makers.generated.go:227` "return endpoint.MakeCycleAnalyticsInputSource(ctx, cfg, env, nil)" — `subject:5bd409f67e5f rule:dbc8eaff63e2`
- [x] SA-TEST-001 — ok — `analyticsservice/internal/functions/endpoint/local_sources_test.go:50` "require.Equal(t, expected, produced)" — "local_sources_test.go — current: checks the exact events produced by this source, their collection before Done and the lifecycle; only a stub comment was removed from the source." — `subject:fc0ca78122c9 rule:0216d2d38799`
- [x] SA-TASK-006 — ok — `analyticsservice/internal/functions/endpoint/cycleanalyticsinputsource.go:38` "Key:   \"cycle\"," / `analyticsservice/internal/functions/endpoint/cycleanalyticsinputsource.go:39` "Value: 0," — "Nothing described is missing: one event with the described key and value." — `subject:6c68dd89a8a0 rule:c2d8f85e0cd8`
