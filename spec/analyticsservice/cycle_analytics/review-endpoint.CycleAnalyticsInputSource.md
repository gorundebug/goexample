# Review: CycleAnalyticsInputSource

| Field | Value |
|-------|-------|
| Task | `task-endpoint.CycleAnalyticsInputSource.md` |
| Subject | `analyticsservice/internal/functions/endpoint/cycleanalyticsinputsource.go` |
| Identity | `analyticsservice/golang/endpoint/CycleAnalyticsInputSource/source` |

- [x] SA-MAKER-003 — ok — `analyticsservice/internal/functions/endpoint/cycleanalyticsinputsource.go:107` "func MakeCycleAnalyticsInputSource(ctx context.Context, cfg *runtimecfg.CustomEndpointConfig, env environment.ServiceEnvironment, _ *CycleAnalyticsInputSourceDependencies) (*CycleAnalyticsInputSource, error) {" / `analyticsservice/internal/functions/endpoint/cycleanalyticsinputsource.go:100` "type CycleAnalyticsInputSourceDependencies struct{}" / `analyticsservice/internal/functions/endpoint/cycleanalyticsinputsource.go:108` "return &CycleAnalyticsInputSource{}, nil" — `subject:26e108ab51c2 rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `analyticsservice/internal/functions/endpoint/cycleanalyticsinputsource.go:107` "func MakeCycleAnalyticsInputSource(ctx context.Context, cfg *runtimecfg.CustomEndpointConfig, env environment.ServiceEnvironment, _ *CycleAnalyticsInputSourceDependencies) (*CycleAnalyticsInputSource, error) {" / `analyticsservice/internal/app/makers.generated.go:227` "return endpoint.MakeCycleAnalyticsInputSource(ctx, cfg, env, nil)" — `subject:26e108ab51c2 rule:dbc8eaff63e2`
