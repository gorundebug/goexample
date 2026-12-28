# Review: ProcessOrderItemSink

| Field | Value |
|-------|-------|
| Task | `task-endpoint.ProcessOrderItemSink.md` |
| Subject | `orderservice/internal/functions/endpoint/processorderitemsink.go` |
| Identity | `orderservice/golang/endpoint/ProcessOrderItemSink/sink` |

- [x] SA-MAKER-003 — ok — `orderservice/internal/functions/endpoint/processorderitemsink.go:111` "func MakeProcessOrderItemSink(ctx context.Context, cfg *runtimecfg.GrpcEndpointConfig, env environment.ServiceEnvironment, _ *ProcessOrderItemSinkDependencies) (*ProcessOrderItemSink, error) {" / `orderservice/internal/functions/endpoint/processorderitemsink.go:108` "type ProcessOrderItemSinkDependencies struct{}" / `orderservice/internal/functions/endpoint/processorderitemsink.go:112` "return &ProcessOrderItemSink{}, nil" — `subject:1a7b1f962cf6 rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `orderservice/internal/functions/endpoint/processorderitemsink.go:111` "func MakeProcessOrderItemSink(ctx context.Context, cfg *runtimecfg.GrpcEndpointConfig, env environment.ServiceEnvironment, _ *ProcessOrderItemSinkDependencies) (*ProcessOrderItemSink, error) {" / `orderservice/internal/app/makers.generated.go:169` "return endpoint.MakeProcessOrderItemSink(ctx, cfg, env, nil)" — `subject:1a7b1f962cf6 rule:dbc8eaff63e2`
- [x] SA-ERROR-002 — ok — `orderservice/internal/functions/endpoint/processorderitemsink.go:70` "return fmt.Errorf(\"send ProcessOrderItem request: %w\", err)" / `orderservice/internal/functions/endpoint/processorderitemsink.go:94` "sc.Logger.Error(ctx, \"order item request failed\", log.Err(err))" — `subject:3d2b301de5a9 rule:c3948681de40`
- [x] SA-TASK-006 — ok — `orderservice/internal/functions/endpoint/processorderitemsink.go:84` "UnitPrice:    handlerState.data.unitPrice," / `orderservice/internal/functions/endpoint/processorderitemsink.go:101` "Status:       \"PROCESSING_ERROR\"," — "Nothing described is missing: the response is combined with the original item and a failed call gives a non-reserved result with its message." — `subject:6372a584b393 rule:c2d8f85e0cd8`
