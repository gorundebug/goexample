# Review: SubstreamAnalyticsResultSink

| Field | Value |
|-------|-------|
| Task | `task-endpoint.SubstreamAnalyticsResultSink.md` |
| Subject | `analyticsservice/internal/functions/endpoint/substreamanalyticsresultsink.go` |
| Identity | `analyticsservice/golang/endpoint/SubstreamAnalyticsResultSink/sink` |

- [x] SA-MAKER-003 — ok — `analyticsservice/internal/functions/endpoint/substreamanalyticsresultsink.go:70` "func MakeSubstreamAnalyticsResultSink(ctx context.Context, cfg *runtimecfg.CustomEndpointConfig, env environment.ServiceEnvironment, _ *SubstreamAnalyticsResultSinkDependencies) (*SubstreamAnalyticsResultSink, error) {" / `analyticsservice/internal/functions/endpoint/substreamanalyticsresultsink.go:63` "type SubstreamAnalyticsResultSinkDependencies struct{}" / `analyticsservice/internal/functions/endpoint/substreamanalyticsresultsink.go:71` "return &SubstreamAnalyticsResultSink{}, nil" — `subject:dc85a5069786 rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `analyticsservice/internal/functions/endpoint/substreamanalyticsresultsink.go:70` "func MakeSubstreamAnalyticsResultSink(ctx context.Context, cfg *runtimecfg.CustomEndpointConfig, env environment.ServiceEnvironment, _ *SubstreamAnalyticsResultSinkDependencies) (*SubstreamAnalyticsResultSink, error) {" / `analyticsservice/internal/app/makers.generated.go:252` "return endpoint.MakeSubstreamAnalyticsResultSink(ctx, cfg, env, nil)" — `subject:dc85a5069786 rule:dbc8eaff63e2`
- [x] SA-TASK-006 — ok — `analyticsservice/internal/functions/endpoint/substreamanalyticsresultsink.go:50` "value.Total != 14 || value.Kind != \"substream\"" — "Nothing described is missing: any other result returns an error. Not mentioned: the kind of the result is checked too." — `subject:69e0fa838cb6 rule:c2d8f85e0cd8`
