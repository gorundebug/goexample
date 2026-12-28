# Review: MapToOrderState

| Field | Value |
|-------|-------|
| Task | `task-order.MapToOrderState.md` |
| Subject | `orderservice/internal/functions/order/maptoorderstate.go` |
| Identity | `orderservice/golang/order/MapToOrderState/operator` |

- [x] SA-MAKER-003 — ok — `orderservice/internal/functions/order/maptoorderstate.go:40` "func MakeMapToOrderState(ctx context.Context, cfg *runtimecfg.MapStreamConfig, env environment.ServiceEnvironment, _ *MapToOrderStateDependencies) (*MapToOrderState, error) {" / `orderservice/internal/functions/order/maptoorderstate.go:35` "type MapToOrderStateDependencies struct{}" / `orderservice/internal/functions/order/maptoorderstate.go:41` "return &MapToOrderState{}, nil" — `subject:4ed07c8b8abf rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `orderservice/internal/functions/order/maptoorderstate.go:40` "func MakeMapToOrderState(ctx context.Context, cfg *runtimecfg.MapStreamConfig, env environment.ServiceEnvironment, _ *MapToOrderStateDependencies) (*MapToOrderState, error) {" / `orderservice/internal/app/makers.generated.go:143` "return order.MakeMapToOrderState(ctx, cfg, env, nil)" — `subject:4ed07c8b8abf rule:dbc8eaff63e2`
- [x] SA-TEST-001 — ok — `orderservice/internal/functions/order/maptoorderstate_test.go:34` "assert.Empty(t, collected[0].ConfirmedItems)" — "maptoorderstate_test.go — updated: the outdated description about collected items was replaced by the current requirement; the assertions already matched it." — `subject:f4f712b722bd rule:0216d2d38799`
- [x] SA-TASK-006 — ok — `orderservice/internal/functions/order/maptoorderstate.go:28` "Status:      \"TIMED_OUT\"," / `orderservice/internal/functions/order/maptoorderstate.go:29` "TotalAmount: value.TotalAmount," — "Nothing described is missing: the order ID, total and time are set and no item results are added." — `subject:406307b50138 rule:c2d8f85e0cd8`
