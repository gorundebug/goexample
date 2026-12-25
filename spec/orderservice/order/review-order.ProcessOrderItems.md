# Review: ProcessOrderItems

| Field | Value |
|-------|-------|
| Task | `task-order.ProcessOrderItems.md` |
| Subject | `orderservice/internal/functions/order/processorderitems.go` |
| Identity | `orderservice/golang/order/ProcessOrderItems/operator` |

- [x] SA-MAKER-003 — ok — `orderservice/internal/functions/order/processorderitems.go:34` "func MakeProcessOrderItems(ctx context.Context, cfg *runtimecfg.FlatMapStreamConfig, env environment.ServiceEnvironment, _ *ProcessOrderItemsDependencies) (*ProcessOrderItems, error) {" / `orderservice/internal/functions/order/processorderitems.go:29` "type ProcessOrderItemsDependencies struct{}" / `orderservice/internal/functions/order/processorderitems.go:35` "return &ProcessOrderItems{}, nil" — `subject:cd466970f85d rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `orderservice/internal/functions/order/processorderitems.go:34` "func MakeProcessOrderItems(ctx context.Context, cfg *runtimecfg.FlatMapStreamConfig, env environment.ServiceEnvironment, _ *ProcessOrderItemsDependencies) (*ProcessOrderItems, error) {" / `orderservice/internal/app/makers.generated.go:118` "return order.MakeProcessOrderItems(ctx, cfg, env, nil)" — `subject:cd466970f85d rule:dbc8eaff63e2`
