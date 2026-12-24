# Review: ProcessOrderItemSink

| Field | Value |
|-------|-------|
| Task | `task-endpoint.ProcessOrderItemSink.md` |
| Subject | `orderservice/internal/functions/endpoint/processorderitemsink.go` |
| Identity | `orderservice/golang/endpoint/ProcessOrderItemSink/sink` |

- [x] SA-MAKER-003 — ok — `orderservice/internal/functions/endpoint/processorderitemsink.go:100` "func MakeProcessOrderItemSink(ctx context.Context, cfg *runtimecfg.GrpcEndpointConfig, env environment.ServiceEnvironment, _ *ProcessOrderItemSinkDependencies) (*ProcessOrderItemSink, error) {" / `orderservice/internal/functions/endpoint/processorderitemsink.go:98` "type ProcessOrderItemSinkDependencies struct{}" / `orderservice/internal/functions/endpoint/processorderitemsink.go:101` "return &ProcessOrderItemSink{}, nil" — `subject:9de10bebd827 rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `orderservice/internal/functions/endpoint/processorderitemsink.go:100` "func MakeProcessOrderItemSink(ctx context.Context, cfg *runtimecfg.GrpcEndpointConfig, env environment.ServiceEnvironment, _ *ProcessOrderItemSinkDependencies) (*ProcessOrderItemSink, error) {" / `orderservice/internal/app/makers.generated.go:168` "return endpoint.MakeProcessOrderItemSink(ctx, cfg, env, nil)" — `subject:9de10bebd827 rule:dbc8eaff63e2`
