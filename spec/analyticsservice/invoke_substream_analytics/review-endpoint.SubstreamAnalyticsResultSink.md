# Review: SubstreamAnalyticsResultSink

| Field | Value |
|-------|-------|
| Task | `task-endpoint.SubstreamAnalyticsResultSink.md` |
| Subject | `analyticsservice/internal/functions/endpoint/substreamanalyticsresultsink.go` |
| Identity | `analyticsservice/golang/endpoint/SubstreamAnalyticsResultSink/sink` |

- [x] SA-MAKER-003 — ok — `analyticsservice/internal/functions/endpoint/substreamanalyticsresultsink.go:77` "func MakeSubstreamAnalyticsResultSink(ctx context.Context, cfg *runtimecfg.CustomEndpointConfig, env environment.ServiceEnvironment, _ *SubstreamAnalyticsResultSinkDependencies) (*SubstreamAnalyticsResultSink, error) {" / `analyticsservice/internal/functions/endpoint/substreamanalyticsresultsink.go:70` "type SubstreamAnalyticsResultSinkDependencies struct{}" / `analyticsservice/internal/functions/endpoint/substreamanalyticsresultsink.go:78` "return &SubstreamAnalyticsResultSink{}, nil" — `subject:bf42a7c42036 rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `analyticsservice/internal/functions/endpoint/substreamanalyticsresultsink.go:77` "func MakeSubstreamAnalyticsResultSink(ctx context.Context, cfg *runtimecfg.CustomEndpointConfig, env environment.ServiceEnvironment, _ *SubstreamAnalyticsResultSinkDependencies) (*SubstreamAnalyticsResultSink, error) {" / `analyticsservice/internal/app/makers.generated.go:252` "return endpoint.MakeSubstreamAnalyticsResultSink(ctx, cfg, env, nil)" — `subject:bf42a7c42036 rule:dbc8eaff63e2`
