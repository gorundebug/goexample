# Review: OrderProcessedEndpointSource

| Field | Value |
|-------|-------|
| Task | `task-endpoint.OrderProcessedEndpointSource.md` |
| Subject | `analyticsservice/internal/functions/endpoint/orderprocessedendpointsource.go` |
| Identity | `analyticsservice/golang/endpoint/OrderProcessedEndpointSource/source` |

- [x] SA-MAKER-003 — ok — `analyticsservice/internal/functions/endpoint/orderprocessedendpointsource.go:116` "func MakeOrderProcessedEndpointSource(ctx context.Context, cfg *runtimecfg.KafkaEndpointConfig, env environment.ServiceEnvironment, _ *OrderProcessedEndpointSourceDependencies) (*OrderProcessedEndpointSource, error) {" / `analyticsservice/internal/functions/endpoint/orderprocessedendpointsource.go:114` "type OrderProcessedEndpointSourceDependencies struct{}" / `analyticsservice/internal/functions/endpoint/orderprocessedendpointsource.go:117` "return &OrderProcessedEndpointSource{}, nil" — `subject:9b56a98d175e rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `analyticsservice/internal/functions/endpoint/orderprocessedendpointsource.go:116` "func MakeOrderProcessedEndpointSource(ctx context.Context, cfg *runtimecfg.KafkaEndpointConfig, env environment.ServiceEnvironment, _ *OrderProcessedEndpointSourceDependencies) (*OrderProcessedEndpointSource, error) {" / `analyticsservice/internal/app/makers.generated.go:187` "return endpoint.MakeOrderProcessedEndpointSource(ctx, cfg, env, nil)" — `subject:9b56a98d175e rule:dbc8eaff63e2`
