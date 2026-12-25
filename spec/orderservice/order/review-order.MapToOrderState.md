# Review: MapToOrderState

| Field | Value |
|-------|-------|
| Task | `task-order.MapToOrderState.md` |
| Subject | `orderservice/internal/functions/order/maptoorderstate.go` |
| Identity | `orderservice/golang/order/MapToOrderState/operator` |

- [x] SA-MAKER-003 — ok — `orderservice/internal/functions/order/maptoorderstate.go:33` "func MakeMapToOrderState(ctx context.Context, cfg *runtimecfg.MapStreamConfig, env environment.ServiceEnvironment, _ *MapToOrderStateDependencies) (*MapToOrderState, error) {" / `orderservice/internal/functions/order/maptoorderstate.go:28` "type MapToOrderStateDependencies struct{}" / `orderservice/internal/functions/order/maptoorderstate.go:34` "return &MapToOrderState{}, nil" — `subject:c1f43b10fd13 rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `orderservice/internal/functions/order/maptoorderstate.go:33` "func MakeMapToOrderState(ctx context.Context, cfg *runtimecfg.MapStreamConfig, env environment.ServiceEnvironment, _ *MapToOrderStateDependencies) (*MapToOrderState, error) {" / `orderservice/internal/app/makers.generated.go:142` "return order.MakeMapToOrderState(ctx, cfg, env, nil)" — `subject:c1f43b10fd13 rule:dbc8eaff63e2`
