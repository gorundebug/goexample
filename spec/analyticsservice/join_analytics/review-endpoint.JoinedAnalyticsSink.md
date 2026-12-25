# Review: JoinedAnalyticsSink

| Field | Value |
|-------|-------|
| Task | `task-endpoint.JoinedAnalyticsSink.md` |
| Subject | `analyticsservice/internal/functions/endpoint/joinedanalyticssink.go` |
| Identity | `analyticsservice/golang/endpoint/JoinedAnalyticsSink/sink` |

- [x] SA-MAKER-003 — ok — `analyticsservice/internal/functions/endpoint/joinedanalyticssink.go:82` "func MakeJoinedAnalyticsSink(ctx context.Context, cfg *runtimecfg.CustomEndpointConfig, env environment.ServiceEnvironment, _ *JoinedAnalyticsSinkDependencies) (*JoinedAnalyticsSink, error) {" / `analyticsservice/internal/functions/endpoint/joinedanalyticssink.go:75` "type JoinedAnalyticsSinkDependencies struct{}" / `analyticsservice/internal/functions/endpoint/joinedanalyticssink.go:83` "return &JoinedAnalyticsSink{}, nil" — `subject:e75d168ef172 rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `analyticsservice/internal/functions/endpoint/joinedanalyticssink.go:82` "func MakeJoinedAnalyticsSink(ctx context.Context, cfg *runtimecfg.CustomEndpointConfig, env environment.ServiceEnvironment, _ *JoinedAnalyticsSinkDependencies) (*JoinedAnalyticsSink, error) {" / `analyticsservice/internal/app/makers.generated.go:260` "return endpoint.MakeJoinedAnalyticsSink(ctx, cfg, env, nil)" — `subject:e75d168ef172 rule:dbc8eaff63e2`
