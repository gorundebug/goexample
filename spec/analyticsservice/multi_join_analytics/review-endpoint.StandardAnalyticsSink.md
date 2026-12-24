# Review: StandardAnalyticsSink

| Field | Value |
|-------|-------|
| Task | `task-endpoint.StandardAnalyticsSink.md` |
| Subject | `analyticsservice/internal/functions/endpoint/standardanalyticssink.go` |
| Identity | `analyticsservice/golang/endpoint/StandardAnalyticsSink/sink` |

- [x] SA-MAKER-003 — ok — `analyticsservice/internal/functions/endpoint/standardanalyticssink.go:76` "func MakeStandardAnalyticsSink(ctx context.Context, cfg *runtimecfg.CustomEndpointConfig, env environment.ServiceEnvironment, _ *StandardAnalyticsSinkDependencies) (*StandardAnalyticsSink, error) {" / `analyticsservice/internal/functions/endpoint/standardanalyticssink.go:74` "type StandardAnalyticsSinkDependencies struct{}" / `analyticsservice/internal/functions/endpoint/standardanalyticssink.go:77` "return &StandardAnalyticsSink{}, nil" — `subject:1a3acdcc1d60 rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `analyticsservice/internal/functions/endpoint/standardanalyticssink.go:76` "func MakeStandardAnalyticsSink(ctx context.Context, cfg *runtimecfg.CustomEndpointConfig, env environment.ServiceEnvironment, _ *StandardAnalyticsSinkDependencies) (*StandardAnalyticsSink, error) {" / `analyticsservice/internal/app/makers.generated.go:276` "return endpoint.MakeStandardAnalyticsSink(ctx, cfg, env, nil)" — `subject:1a3acdcc1d60 rule:dbc8eaff63e2`
