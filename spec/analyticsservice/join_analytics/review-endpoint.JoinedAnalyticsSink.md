# Review: JoinedAnalyticsSink

| Field | Value |
|-------|-------|
| Task | `task-endpoint.JoinedAnalyticsSink.md` |
| Subject | `analyticsservice/internal/functions/endpoint/joinedanalyticssink.go` |
| Identity | `analyticsservice/golang/endpoint/JoinedAnalyticsSink/sink` |

- [x] SA-MAKER-003 — ok — `analyticsservice/internal/functions/endpoint/joinedanalyticssink.go:81` "func MakeJoinedAnalyticsSink(ctx context.Context, cfg *runtimecfg.CustomEndpointConfig, env environment.ServiceEnvironment, _ *JoinedAnalyticsSinkDependencies) (*JoinedAnalyticsSink, error) {" / `analyticsservice/internal/functions/endpoint/joinedanalyticssink.go:79` "type JoinedAnalyticsSinkDependencies struct{}" / `analyticsservice/internal/functions/endpoint/joinedanalyticssink.go:82` "return &JoinedAnalyticsSink{}, nil" — `subject:6d7cd28f3287 rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `analyticsservice/internal/functions/endpoint/joinedanalyticssink.go:81` "func MakeJoinedAnalyticsSink(ctx context.Context, cfg *runtimecfg.CustomEndpointConfig, env environment.ServiceEnvironment, _ *JoinedAnalyticsSinkDependencies) (*JoinedAnalyticsSink, error) {" / `analyticsservice/internal/app/makers.generated.go:260` "return endpoint.MakeJoinedAnalyticsSink(ctx, cfg, env, nil)" — `subject:6d7cd28f3287 rule:dbc8eaff63e2`
