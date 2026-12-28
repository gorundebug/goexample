# Review: OrderProcessedEndpointSink

| Field | Value |
|-------|-------|
| Task | `task-endpoint.OrderProcessedEndpointSink.md` |
| Subject | `orderservice/internal/functions/endpoint/orderprocessedendpointsink.go` |
| Identity | `orderservice/golang/endpoint/OrderProcessedEndpointSink/sink` |

- [x] SA-MAKER-003 — ok — `orderservice/internal/functions/endpoint/orderprocessedendpointsink.go:89` "func MakeOrderProcessedEndpointSink(ctx context.Context, cfg *runtimecfg.KafkaEndpointConfig, env environment.ServiceEnvironment, _ *OrderProcessedEndpointSinkDependencies) (*OrderProcessedEndpointSink, error) {" / `orderservice/internal/functions/endpoint/orderprocessedendpointsink.go:82` "type OrderProcessedEndpointSinkDependencies struct{}" / `orderservice/internal/functions/endpoint/orderprocessedendpointsink.go:90` "return &OrderProcessedEndpointSink{}, nil" — `subject:54bf28167ad7 rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `orderservice/internal/functions/endpoint/orderprocessedendpointsink.go:89` "func MakeOrderProcessedEndpointSink(ctx context.Context, cfg *runtimecfg.KafkaEndpointConfig, env environment.ServiceEnvironment, _ *OrderProcessedEndpointSinkDependencies) (*OrderProcessedEndpointSink, error) {" / `orderservice/internal/app/makers.generated.go:177` "return endpoint.MakeOrderProcessedEndpointSink(ctx, cfg, env, nil)" — `subject:54bf28167ad7 rule:dbc8eaff63e2`
- [x] SA-ERROR-002 — ok — `orderservice/internal/functions/endpoint/orderprocessedendpointsink.go:59` "return fmt.Errorf(\"encode OrderProcessed message: %w\", err)" / `orderservice/internal/functions/endpoint/orderprocessedendpointsink.go:70` "return fmt.Errorf(\"deliver OrderProcessed message: %w\", err)" — `subject:7f3d33c49138 rule:c3948681de40`
- [x] SA-TEST-001 — ok — `orderservice/internal/functions/endpoint/kafka_lifecycle_test.go:121` "require.ErrorIs(t, orderProcessedDeliveryResult(0, 0, failure), failure)" — "kafka_lifecycle_test.go — updated: a new case checks that a delivery failure keeps its cause; topic, key, payload and stream ID checks stay valid." — `subject:9cb354843867 rule:0216d2d38799`
- [x] SA-TASK-006 — ok — `orderservice/internal/functions/endpoint/orderprocessedendpointsink.go:61` "msg.Key = []byte(value.OrderID)" / `orderservice/internal/functions/endpoint/orderprocessedendpointsink.go:62` "msg.Value = payload" — "Nothing described is missing: the complete event is sent with the order ID as the key. Statements about consumers belong to the source. Not mentioned: a failed delivery becomes the error result of the sink." — `subject:bab9f35fba54 rule:c2d8f85e0cd8`
