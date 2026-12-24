# Review: SubstreamAnalyticsInputSource

| Field | Value |
|-------|-------|
| Task | `task-endpoint.SubstreamAnalyticsInputSource.md` |
| Subject | `analyticsservice/internal/functions/endpoint/substreamanalyticsinputsource.go` |
| Identity | `analyticsservice/golang/endpoint/SubstreamAnalyticsInputSource/source` |

- [x] SA-MAKER-003 — ok — `analyticsservice/internal/functions/endpoint/substreamanalyticsinputsource.go:106` "func MakeSubstreamAnalyticsInputSource(ctx context.Context, cfg *runtimecfg.CustomEndpointConfig, env environment.ServiceEnvironment, _ *SubstreamAnalyticsInputSourceDependencies) (*SubstreamAnalyticsInputSource, error) {" / `analyticsservice/internal/functions/endpoint/substreamanalyticsinputsource.go:104` "type SubstreamAnalyticsInputSourceDependencies struct{}" / `analyticsservice/internal/functions/endpoint/substreamanalyticsinputsource.go:107` "return &SubstreamAnalyticsInputSource{}, nil" — `subject:559d33eec467 rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `analyticsservice/internal/functions/endpoint/substreamanalyticsinputsource.go:106` "func MakeSubstreamAnalyticsInputSource(ctx context.Context, cfg *runtimecfg.CustomEndpointConfig, env environment.ServiceEnvironment, _ *SubstreamAnalyticsInputSourceDependencies) (*SubstreamAnalyticsInputSource, error) {" / `analyticsservice/internal/app/makers.generated.go:235` "return endpoint.MakeSubstreamAnalyticsInputSource(ctx, cfg, env, nil)" — `subject:559d33eec467 rule:dbc8eaff63e2`
