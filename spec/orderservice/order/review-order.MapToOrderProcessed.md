# Review: MapToOrderProcessed

| Field | Value |
|-------|-------|
| Task | `task-order.MapToOrderProcessed.md` |
| Subject | `orderservice/internal/functions/order/maptoorderprocessed.go` |
| Identity | `orderservice/golang/order/MapToOrderProcessed/operator` |

- [x] SA-MAKER-003 — ok — `orderservice/internal/functions/order/maptoorderprocessed.go:65` "func MakeMapToOrderProcessed(ctx context.Context, cfg *runtimecfg.MapStreamConfig, env environment.ServiceEnvironment, _ *MapToOrderProcessedDependencies) (*MapToOrderProcessed, error) {" / `orderservice/internal/functions/order/maptoorderprocessed.go:63` "type MapToOrderProcessedDependencies struct{}" / `orderservice/internal/functions/order/maptoorderprocessed.go:66` "return &MapToOrderProcessed{}, nil" — `subject:057dcf0a5d46 rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `orderservice/internal/functions/order/maptoorderprocessed.go:65` "func MakeMapToOrderProcessed(ctx context.Context, cfg *runtimecfg.MapStreamConfig, env environment.ServiceEnvironment, _ *MapToOrderProcessedDependencies) (*MapToOrderProcessed, error) {" / `orderservice/internal/app/makers.generated.go:150` "return order.MakeMapToOrderProcessed(ctx, cfg, env, nil)" — `subject:057dcf0a5d46 rule:dbc8eaff63e2`
