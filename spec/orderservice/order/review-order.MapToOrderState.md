# Review: MapToOrderState

| Field | Value |
|-------|-------|
| Task | `task-order.MapToOrderState.md` |
| Subject | `orderservice/internal/functions/order/maptoorderstate.go` |
| Identity | `orderservice/golang/order/MapToOrderState/operator` |

- [x] SA-MAKER-003 — ok — `orderservice/internal/functions/order/maptoorderstate.go:32` "func MakeMapToOrderState(ctx context.Context, cfg *runtimecfg.MapStreamConfig, env environment.ServiceEnvironment, _ *MapToOrderStateDependencies) (*MapToOrderState, error) {" / `orderservice/internal/functions/order/maptoorderstate.go:30` "type MapToOrderStateDependencies struct{}" / `orderservice/internal/functions/order/maptoorderstate.go:33` "return &MapToOrderState{}, nil" — `subject:238ef35fcc98 rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `orderservice/internal/functions/order/maptoorderstate.go:32` "func MakeMapToOrderState(ctx context.Context, cfg *runtimecfg.MapStreamConfig, env environment.ServiceEnvironment, _ *MapToOrderStateDependencies) (*MapToOrderState, error) {" / `orderservice/internal/app/makers.generated.go:142` "return order.MakeMapToOrderState(ctx, cfg, env, nil)" — `subject:238ef35fcc98 rule:dbc8eaff63e2`
