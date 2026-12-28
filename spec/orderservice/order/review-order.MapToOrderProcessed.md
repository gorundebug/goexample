# Review: MapToOrderProcessed

| Field | Value |
|-------|-------|
| Task | `task-order.MapToOrderProcessed.md` |
| Subject | `orderservice/internal/functions/order/maptoorderprocessed.go` |
| Identity | `orderservice/golang/order/MapToOrderProcessed/operator` |

- [x] SA-MAKER-003 — ok — `orderservice/internal/functions/order/maptoorderprocessed.go:74` "func MakeMapToOrderProcessed(ctx context.Context, cfg *runtimecfg.MapStreamConfig, env environment.ServiceEnvironment, _ *MapToOrderProcessedDependencies) (*MapToOrderProcessed, error) {" / `orderservice/internal/functions/order/maptoorderprocessed.go:69` "type MapToOrderProcessedDependencies struct{}" / `orderservice/internal/functions/order/maptoorderprocessed.go:75` "return &MapToOrderProcessed{}, nil" — `subject:a9d9d90a61ae rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `orderservice/internal/functions/order/maptoorderprocessed.go:74` "func MakeMapToOrderProcessed(ctx context.Context, cfg *runtimecfg.MapStreamConfig, env environment.ServiceEnvironment, _ *MapToOrderProcessedDependencies) (*MapToOrderProcessed, error) {" / `orderservice/internal/app/makers.generated.go:151` "return order.MakeMapToOrderProcessed(ctx, cfg, env, nil)" — `subject:a9d9d90a61ae rule:dbc8eaff63e2`
- [x] SA-TEST-001 — ok — `orderservice/internal/functions/order/maptoorderprocessed_test.go:37` "assert.Equal(t, \"9:order-1235:items3:one3:two\", collected[0].EventID)" — "maptoorderprocessed_test.go — current: checks the deterministic event ID with sorted items, status, time, counts and failure reason." — `subject:d1e5fb7a279a rule:0216d2d38799`
- [x] SA-TASK-006 — ok — `orderservice/internal/functions/order/maptoorderprocessed.go:46` "sort.Strings(itemIDs)" / `orderservice/internal/functions/order/maptoorderprocessed.go:44` "failureReason = value.Status" — "Nothing described is missing: the event ID consists of the order ID, the kind and the sorted item IDs; status, time, counts and failure reason are filled." — `subject:989b0f0dd1c9 rule:c2d8f85e0cd8`
