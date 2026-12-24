# Review: ProcessOrderItemSource

| Field | Value |
|-------|-------|
| Task | `task-endpoint.ProcessOrderItemSource.md` |
| Subject | `inventoryservice/internal/functions/endpoint/processorderitemsource.go` |
| Identity | `inventoryservice/golang/endpoint/ProcessOrderItemSource/source` |

- [x] SA-MAKER-003 — ok — `inventoryservice/internal/functions/endpoint/processorderitemsource.go:73` "func MakeProcessOrderItemSource(ctx context.Context, cfg *runtimecfg.GrpcEndpointConfig, env environment.ServiceEnvironment, _ *ProcessOrderItemSourceDependencies) (*ProcessOrderItemSource, error) {" / `inventoryservice/internal/functions/endpoint/processorderitemsource.go:71` "type ProcessOrderItemSourceDependencies struct{}" / `inventoryservice/internal/functions/endpoint/processorderitemsource.go:74` "return &ProcessOrderItemSource{}, nil" — `subject:fffdb68007f7 rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `inventoryservice/internal/functions/endpoint/processorderitemsource.go:73` "func MakeProcessOrderItemSource(ctx context.Context, cfg *runtimecfg.GrpcEndpointConfig, env environment.ServiceEnvironment, _ *ProcessOrderItemSourceDependencies) (*ProcessOrderItemSource, error) {" / `inventoryservice/internal/app/makers.generated.go:87` "return endpoint.MakeProcessOrderItemSource(ctx, cfg, env, nil)" — `subject:fffdb68007f7 rule:dbc8eaff63e2`
