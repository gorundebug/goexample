# Review: MapOrderItemResultToOrderState

| Field | Value |
|-------|-------|
| Task | `task-order.MapOrderItemResultToOrderState.md` |
| Subject | `orderservice/internal/functions/order/maporderitemresulttoorderstate.go` |
| Identity | `orderservice/golang/order/MapOrderItemResultToOrderState/operator` |

- [x] SA-MAKER-003 — ok — `orderservice/internal/functions/order/maporderitemresulttoorderstate.go:46` "func MakeMapOrderItemResultToOrderState(ctx context.Context, cfg *runtimecfg.MapStreamConfig, env environment.ServiceEnvironment, _ *MapOrderItemResultToOrderStateDependencies) (*MapOrderItemResultToOrderState, error) {" / `orderservice/internal/functions/order/maporderitemresulttoorderstate.go:41` "type MapOrderItemResultToOrderStateDependencies struct{}" / `orderservice/internal/functions/order/maporderitemresulttoorderstate.go:47` "return &MapOrderItemResultToOrderState{}, nil" — `subject:9b3d3fb367d5 rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `orderservice/internal/functions/order/maporderitemresulttoorderstate.go:46` "func MakeMapOrderItemResultToOrderState(ctx context.Context, cfg *runtimecfg.MapStreamConfig, env environment.ServiceEnvironment, _ *MapOrderItemResultToOrderStateDependencies) (*MapOrderItemResultToOrderState, error) {" / `orderservice/internal/app/makers.generated.go:127` "return order.MakeMapOrderItemResultToOrderState(ctx, cfg, env, nil)" — `subject:9b3d3fb367d5 rule:dbc8eaff63e2`
- [x] SA-TEST-001 — ok — `orderservice/internal/functions/order/maporderitemresulttoorderstate_test.go:39` "assert.Equal(t, []*types2.OrderItemResult{value}, collected[0].ConfirmedItems)" — "maporderitemresulttoorderstate_test.go — updated: the preserved inventory result and the processing time are now checked in addition to order ID and status." — `subject:eb7e1f0b9850 rule:0216d2d38799`
- [x] SA-TASK-006 — ok — `orderservice/internal/functions/order/maporderitemresulttoorderstate.go:29` "if value.Reserved {" / `orderservice/internal/functions/order/maporderitemresulttoorderstate.go:35` "ConfirmedItems: []*types2.OrderItemResult{value}," — "Nothing described is missing: one result, its order ID, the status by reservation and the time are set." — `subject:22dc070e079b rule:c2d8f85e0cd8`
