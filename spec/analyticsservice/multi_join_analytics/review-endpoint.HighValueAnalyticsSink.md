# Review: HighValueAnalyticsSink

| Field | Value |
|-------|-------|
| Task | `task-endpoint.HighValueAnalyticsSink.md` |
| Subject | `analyticsservice/internal/functions/endpoint/highvalueanalyticssink.go` |
| Identity | `analyticsservice/golang/endpoint/HighValueAnalyticsSink/sink` |

- [x] SA-MAKER-003 — ok — `analyticsservice/internal/functions/endpoint/highvalueanalyticssink.go:70` "func MakeHighValueAnalyticsSink(ctx context.Context, cfg *runtimecfg.CustomEndpointConfig, env environment.ServiceEnvironment, _ *HighValueAnalyticsSinkDependencies) (*HighValueAnalyticsSink, error) {" / `analyticsservice/internal/functions/endpoint/highvalueanalyticssink.go:63` "type HighValueAnalyticsSinkDependencies struct{}" / `analyticsservice/internal/functions/endpoint/highvalueanalyticssink.go:71` "return &HighValueAnalyticsSink{}, nil" — `subject:4265050fe8fe rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `analyticsservice/internal/functions/endpoint/highvalueanalyticssink.go:70` "func MakeHighValueAnalyticsSink(ctx context.Context, cfg *runtimecfg.CustomEndpointConfig, env environment.ServiceEnvironment, _ *HighValueAnalyticsSinkDependencies) (*HighValueAnalyticsSink, error) {" / `analyticsservice/internal/app/makers.generated.go:268` "return endpoint.MakeHighValueAnalyticsSink(ctx, cfg, env, nil)" — `subject:4265050fe8fe rule:dbc8eaff63e2`
- [x] SA-TASK-006 — ok — `analyticsservice/internal/functions/endpoint/highvalueanalyticssink.go:50` "value.Total != 60 || value.Kind != \"multi\"" — "Nothing described is missing: any other result returns an error. Not mentioned: the kind of the result is checked too." — `subject:6fececdb9482 rule:c2d8f85e0cd8`
