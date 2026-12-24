# Review: SubstreamAnalyticsResultSink

| Field | Value |
|-------|-------|
| Task | `task-endpoint.SubstreamAnalyticsResultSink.md` |
| Subject | `analyticsservice/internal/functions/endpoint/substreamanalyticsresultsink.go` |
| Identity | `analyticsservice/golang/endpoint/SubstreamAnalyticsResultSink/sink` |

- [x] SA-MAKER-003 — ok — `analyticsservice/internal/functions/endpoint/substreamanalyticsresultsink.go:76` "func MakeSubstreamAnalyticsResultSink(ctx context.Context, cfg *runtimecfg.CustomEndpointConfig, env environment.ServiceEnvironment, _ *SubstreamAnalyticsResultSinkDependencies) (*SubstreamAnalyticsResultSink, error) {" / `analyticsservice/internal/functions/endpoint/substreamanalyticsresultsink.go:74` "type SubstreamAnalyticsResultSinkDependencies struct{}" / `analyticsservice/internal/functions/endpoint/substreamanalyticsresultsink.go:77` "return &SubstreamAnalyticsResultSink{}, nil" — `subject:48085f0bc1c6 rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `analyticsservice/internal/functions/endpoint/substreamanalyticsresultsink.go:76` "func MakeSubstreamAnalyticsResultSink(ctx context.Context, cfg *runtimecfg.CustomEndpointConfig, env environment.ServiceEnvironment, _ *SubstreamAnalyticsResultSinkDependencies) (*SubstreamAnalyticsResultSink, error) {" / `analyticsservice/internal/app/makers.generated.go:252` "return endpoint.MakeSubstreamAnalyticsResultSink(ctx, cfg, env, nil)" — `subject:48085f0bc1c6 rule:dbc8eaff63e2`
