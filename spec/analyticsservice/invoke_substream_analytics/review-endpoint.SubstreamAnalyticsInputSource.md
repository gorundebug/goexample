# Review: SubstreamAnalyticsInputSource

| Field | Value |
|-------|-------|
| Task | `task-endpoint.SubstreamAnalyticsInputSource.md` |
| Subject | `analyticsservice/internal/functions/endpoint/substreamanalyticsinputsource.go` |
| Identity | `analyticsservice/golang/endpoint/SubstreamAnalyticsInputSource/source` |

- [x] SA-MAKER-003 — ok — `analyticsservice/internal/functions/endpoint/substreamanalyticsinputsource.go:103` "func MakeSubstreamAnalyticsInputSource(ctx context.Context, cfg *runtimecfg.CustomEndpointConfig, env environment.ServiceEnvironment, _ *SubstreamAnalyticsInputSourceDependencies) (*SubstreamAnalyticsInputSource, error) {" / `analyticsservice/internal/functions/endpoint/substreamanalyticsinputsource.go:96` "type SubstreamAnalyticsInputSourceDependencies struct{}" / `analyticsservice/internal/functions/endpoint/substreamanalyticsinputsource.go:104` "return &SubstreamAnalyticsInputSource{}, nil" — `subject:2242f042d176 rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `analyticsservice/internal/functions/endpoint/substreamanalyticsinputsource.go:103` "func MakeSubstreamAnalyticsInputSource(ctx context.Context, cfg *runtimecfg.CustomEndpointConfig, env environment.ServiceEnvironment, _ *SubstreamAnalyticsInputSourceDependencies) (*SubstreamAnalyticsInputSource, error) {" / `analyticsservice/internal/app/makers.generated.go:235` "return endpoint.MakeSubstreamAnalyticsInputSource(ctx, cfg, env, nil)" — `subject:2242f042d176 rule:dbc8eaff63e2`
- [x] SA-TEST-001 — ok — `analyticsservice/internal/functions/endpoint/local_sources_test.go:50` "require.Equal(t, expected, produced)" — "local_sources_test.go — current: checks the exact events produced by this source, their collection before Done and the lifecycle; only a stub comment was removed from the source." — `subject:f0e26a24e4d6 rule:0216d2d38799`
- [x] SA-TASK-006 — ok — `analyticsservice/internal/functions/endpoint/substreamanalyticsinputsource.go:38` "\"substream\"," / `analyticsservice/internal/functions/endpoint/substreamanalyticsinputsource.go:39` "Value: 7," — "Nothing described is missing: one event with the described key and value." — `subject:aa4f0e6b1f57 rule:c2d8f85e0cd8`
