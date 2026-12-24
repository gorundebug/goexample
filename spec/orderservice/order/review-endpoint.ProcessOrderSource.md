# Review: ProcessOrderSource

| Field | Value |
|-------|-------|
| Task | `task-endpoint.ProcessOrderSource.md` |
| Subject | `orderservice/internal/functions/endpoint/processordersource.go` |
| Identity | `orderservice/golang/endpoint/ProcessOrderSource/source` |

- [x] SA-MAKER-003 — ok — `orderservice/internal/functions/endpoint/processordersource.go:207` "func MakeProcessOrderSource(_ context.Context, cfg *runtimecfg.HttpEndpointConfig, _ environment.ServiceEnvironment, _ *ProcessOrderSourceDependencies) (*ProcessOrderSource, error) {" / `orderservice/internal/functions/endpoint/processordersource.go:205` "type ProcessOrderSourceDependencies struct{}" / `orderservice/internal/functions/endpoint/processordersource.go:209` "return &ProcessOrderSource{" — `subject:f4dff793a62a rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `orderservice/internal/functions/endpoint/processordersource.go:207` "func MakeProcessOrderSource(_ context.Context, cfg *runtimecfg.HttpEndpointConfig, _ environment.ServiceEnvironment, _ *ProcessOrderSourceDependencies) (*ProcessOrderSource, error) {" / `orderservice/internal/app/makers.generated.go:159` "return endpoint.MakeProcessOrderSource(ctx, cfg, env, nil)" — `subject:f4dff793a62a rule:dbc8eaff63e2`
