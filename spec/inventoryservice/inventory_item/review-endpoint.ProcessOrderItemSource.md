# Review: ProcessOrderItemSource

| Field | Value |
|-------|-------|
| Task | `task-endpoint.ProcessOrderItemSource.md` |
| Subject | `inventoryservice/internal/functions/endpoint/processorderitemsource.go` |
| Identity | `inventoryservice/golang/endpoint/ProcessOrderItemSource/source` |

- [x] SA-MAKER-003 — ok — `inventoryservice/internal/functions/endpoint/processorderitemsource.go:74` "func MakeProcessOrderItemSource(ctx context.Context, cfg *runtimecfg.GrpcEndpointConfig, env environment.ServiceEnvironment, _ *ProcessOrderItemSourceDependencies) (*ProcessOrderItemSource, error) {" / `inventoryservice/internal/functions/endpoint/processorderitemsource.go:71` "type ProcessOrderItemSourceDependencies struct{}" / `inventoryservice/internal/functions/endpoint/processorderitemsource.go:75` "return &ProcessOrderItemSource{}, nil" — `subject:a63a6468cc4e rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `inventoryservice/internal/functions/endpoint/processorderitemsource.go:74` "func MakeProcessOrderItemSource(ctx context.Context, cfg *runtimecfg.GrpcEndpointConfig, env environment.ServiceEnvironment, _ *ProcessOrderItemSourceDependencies) (*ProcessOrderItemSource, error) {" / `inventoryservice/internal/app/makers.generated.go:87` "return endpoint.MakeProcessOrderItemSource(ctx, cfg, env, nil)" — `subject:a63a6468cc4e rule:dbc8eaff63e2`
