# Review: MapOrderItemResultToOrderState

| Field | Value |
|-------|-------|
| Task | `task-order.MapOrderItemResultToOrderState.md` |
| Subject | `orderservice/internal/functions/order/maporderitemresulttoorderstate.go` |
| Identity | `orderservice/golang/order/MapOrderItemResultToOrderState/operator` |

- [x] SA-MAKER-003 — ok — `orderservice/internal/functions/order/maporderitemresulttoorderstate.go:40` "func MakeMapOrderItemResultToOrderState(ctx context.Context, cfg *runtimecfg.MapStreamConfig, env environment.ServiceEnvironment, _ *MapOrderItemResultToOrderStateDependencies) (*MapOrderItemResultToOrderState, error) {" / `orderservice/internal/functions/order/maporderitemresulttoorderstate.go:35` "type MapOrderItemResultToOrderStateDependencies struct{}" / `orderservice/internal/functions/order/maporderitemresulttoorderstate.go:41` "return &MapOrderItemResultToOrderState{}, nil" — `subject:fa13ce3155c0 rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `orderservice/internal/functions/order/maporderitemresulttoorderstate.go:40` "func MakeMapOrderItemResultToOrderState(ctx context.Context, cfg *runtimecfg.MapStreamConfig, env environment.ServiceEnvironment, _ *MapOrderItemResultToOrderStateDependencies) (*MapOrderItemResultToOrderState, error) {" / `orderservice/internal/app/makers.generated.go:126` "return order.MakeMapOrderItemResultToOrderState(ctx, cfg, env, nil)" — `subject:fa13ce3155c0 rule:dbc8eaff63e2`
