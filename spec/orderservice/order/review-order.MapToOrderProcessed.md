# Review: MapToOrderProcessed

| Field | Value |
|-------|-------|
| Task | `task-order.MapToOrderProcessed.md` |
| Subject | `orderservice/internal/functions/order/maptoorderprocessed.go` |
| Identity | `orderservice/golang/order/MapToOrderProcessed/operator` |

- [x] SA-MAKER-003 — ok — `orderservice/internal/functions/order/maptoorderprocessed.go:46` "func MakeMapToOrderProcessed(ctx context.Context, cfg *runtimecfg.MapStreamConfig, env environment.ServiceEnvironment, _ *MapToOrderProcessedDependencies) (*MapToOrderProcessed, error) {" / `orderservice/internal/functions/order/maptoorderprocessed.go:44` "type MapToOrderProcessedDependencies struct{}" / `orderservice/internal/functions/order/maptoorderprocessed.go:47` "return &MapToOrderProcessed{}, nil" — `subject:f3cf4d8b05c3 rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `orderservice/internal/functions/order/maptoorderprocessed.go:46` "func MakeMapToOrderProcessed(ctx context.Context, cfg *runtimecfg.MapStreamConfig, env environment.ServiceEnvironment, _ *MapToOrderProcessedDependencies) (*MapToOrderProcessed, error) {" / `orderservice/internal/app/makers.generated.go:150` "return order.MakeMapToOrderProcessed(ctx, cfg, env, nil)" — `subject:f3cf4d8b05c3 rule:dbc8eaff63e2`
