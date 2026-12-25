# Review: SubstreamAnalyticsInputSource

| Field | Value |
|-------|-------|
| Task | `task-endpoint.SubstreamAnalyticsInputSource.md` |
| Subject | `analyticsservice/internal/functions/endpoint/substreamanalyticsinputsource.go` |
| Identity | `analyticsservice/golang/endpoint/SubstreamAnalyticsInputSource/source` |

- [x] SA-MAKER-003 — ok — `analyticsservice/internal/functions/endpoint/substreamanalyticsinputsource.go:107` "func MakeSubstreamAnalyticsInputSource(ctx context.Context, cfg *runtimecfg.CustomEndpointConfig, env environment.ServiceEnvironment, _ *SubstreamAnalyticsInputSourceDependencies) (*SubstreamAnalyticsInputSource, error) {" / `analyticsservice/internal/functions/endpoint/substreamanalyticsinputsource.go:100` "type SubstreamAnalyticsInputSourceDependencies struct{}" / `analyticsservice/internal/functions/endpoint/substreamanalyticsinputsource.go:108` "return &SubstreamAnalyticsInputSource{}, nil" — `subject:ca6fe25f3d76 rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `analyticsservice/internal/functions/endpoint/substreamanalyticsinputsource.go:107` "func MakeSubstreamAnalyticsInputSource(ctx context.Context, cfg *runtimecfg.CustomEndpointConfig, env environment.ServiceEnvironment, _ *SubstreamAnalyticsInputSourceDependencies) (*SubstreamAnalyticsInputSource, error) {" / `analyticsservice/internal/app/makers.generated.go:235` "return endpoint.MakeSubstreamAnalyticsInputSource(ctx, cfg, env, nil)" — `subject:ca6fe25f3d76 rule:dbc8eaff63e2`
