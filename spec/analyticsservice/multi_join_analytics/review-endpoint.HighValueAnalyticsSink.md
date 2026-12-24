# Review: HighValueAnalyticsSink

| Field | Value |
|-------|-------|
| Task | `task-endpoint.HighValueAnalyticsSink.md` |
| Subject | `analyticsservice/internal/functions/endpoint/highvalueanalyticssink.go` |
| Identity | `analyticsservice/golang/endpoint/HighValueAnalyticsSink/sink` |

- [x] SA-MAKER-003 — ok — `analyticsservice/internal/functions/endpoint/highvalueanalyticssink.go:76` "func MakeHighValueAnalyticsSink(ctx context.Context, cfg *runtimecfg.CustomEndpointConfig, env environment.ServiceEnvironment, _ *HighValueAnalyticsSinkDependencies) (*HighValueAnalyticsSink, error) {" / `analyticsservice/internal/functions/endpoint/highvalueanalyticssink.go:74` "type HighValueAnalyticsSinkDependencies struct{}" / `analyticsservice/internal/functions/endpoint/highvalueanalyticssink.go:77` "return &HighValueAnalyticsSink{}, nil" — `subject:ef8567426572 rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `analyticsservice/internal/functions/endpoint/highvalueanalyticssink.go:76` "func MakeHighValueAnalyticsSink(ctx context.Context, cfg *runtimecfg.CustomEndpointConfig, env environment.ServiceEnvironment, _ *HighValueAnalyticsSinkDependencies) (*HighValueAnalyticsSink, error) {" / `analyticsservice/internal/app/makers.generated.go:268` "return endpoint.MakeHighValueAnalyticsSink(ctx, cfg, env, nil)" — `subject:ef8567426572 rule:dbc8eaff63e2`
