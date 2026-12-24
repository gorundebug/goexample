# Review: OrderProcessedEndpointSink

| Field | Value |
|-------|-------|
| Task | `task-endpoint.OrderProcessedEndpointSink.md` |
| Subject | `orderservice/internal/functions/endpoint/orderprocessedendpointsink.go` |
| Identity | `orderservice/golang/endpoint/OrderProcessedEndpointSink/sink` |

- [x] SA-MAKER-003 — ok — `orderservice/internal/functions/endpoint/orderprocessedendpointsink.go:78` "func MakeOrderProcessedEndpointSink(ctx context.Context, cfg *runtimecfg.KafkaEndpointConfig, env environment.ServiceEnvironment, _ *OrderProcessedEndpointSinkDependencies) (*OrderProcessedEndpointSink, error) {" / `orderservice/internal/functions/endpoint/orderprocessedendpointsink.go:76` "type OrderProcessedEndpointSinkDependencies struct{}" / `orderservice/internal/functions/endpoint/orderprocessedendpointsink.go:79` "return &OrderProcessedEndpointSink{}, nil" — `subject:58958a1a6c02 rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `orderservice/internal/functions/endpoint/orderprocessedendpointsink.go:78` "func MakeOrderProcessedEndpointSink(ctx context.Context, cfg *runtimecfg.KafkaEndpointConfig, env environment.ServiceEnvironment, _ *OrderProcessedEndpointSinkDependencies) (*OrderProcessedEndpointSink, error) {" / `orderservice/internal/app/makers.generated.go:176` "return endpoint.MakeOrderProcessedEndpointSink(ctx, cfg, env, nil)" — `subject:58958a1a6c02 rule:dbc8eaff63e2`
