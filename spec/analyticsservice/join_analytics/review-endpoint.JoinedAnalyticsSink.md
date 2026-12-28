# Review: JoinedAnalyticsSink

| Field | Value |
|-------|-------|
| Task | `task-endpoint.JoinedAnalyticsSink.md` |
| Subject | `analyticsservice/internal/functions/endpoint/joinedanalyticssink.go` |
| Identity | `analyticsservice/golang/endpoint/JoinedAnalyticsSink/sink` |

- [x] SA-MAKER-003 — ok — `analyticsservice/internal/functions/endpoint/joinedanalyticssink.go:76` "func MakeJoinedAnalyticsSink(ctx context.Context, cfg *runtimecfg.CustomEndpointConfig, env environment.ServiceEnvironment, _ *JoinedAnalyticsSinkDependencies) (*JoinedAnalyticsSink, error) {" / `analyticsservice/internal/functions/endpoint/joinedanalyticssink.go:69` "type JoinedAnalyticsSinkDependencies struct{}" / `analyticsservice/internal/functions/endpoint/joinedanalyticssink.go:77` "return &JoinedAnalyticsSink{}, nil" — `subject:5afb1839956d rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `analyticsservice/internal/functions/endpoint/joinedanalyticssink.go:76` "func MakeJoinedAnalyticsSink(ctx context.Context, cfg *runtimecfg.CustomEndpointConfig, env environment.ServiceEnvironment, _ *JoinedAnalyticsSinkDependencies) (*JoinedAnalyticsSink, error) {" / `analyticsservice/internal/app/makers.generated.go:260` "return endpoint.MakeJoinedAnalyticsSink(ctx, cfg, env, nil)" — `subject:5afb1839956d rule:dbc8eaff63e2`
- [x] SA-TASK-006 — ok — `analyticsservice/internal/functions/endpoint/joinedanalyticssink.go:54` "expected := map[string]int{\"high-value\": 30, \"standard\": 3}" — "Nothing described is missing: any other result returns an error." — `subject:3c97557fdc41 rule:c2d8f85e0cd8`
