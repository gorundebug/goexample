# Review: AnalyticsShipmentsSource

| Field | Value |
|-------|-------|
| Task | `task-endpoint.AnalyticsShipmentsSource.md` |
| Subject | `analyticsservice/internal/functions/endpoint/analyticsshipmentssource.go` |
| Identity | `analyticsservice/golang/endpoint/AnalyticsShipmentsSource/source` |

- [x] SA-MAKER-003 — ok — `analyticsservice/internal/functions/endpoint/analyticsshipmentssource.go:105` "func MakeAnalyticsShipmentsSource(ctx context.Context, cfg *runtimecfg.CustomEndpointConfig, env environment.ServiceEnvironment, _ *AnalyticsShipmentsSourceDependencies) (*AnalyticsShipmentsSource, error) {" / `analyticsservice/internal/functions/endpoint/analyticsshipmentssource.go:103` "type AnalyticsShipmentsSourceDependencies struct{}" / `analyticsservice/internal/functions/endpoint/analyticsshipmentssource.go:106` "return &AnalyticsShipmentsSource{}, nil" — `subject:236095e6d1b1 rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `analyticsservice/internal/functions/endpoint/analyticsshipmentssource.go:105` "func MakeAnalyticsShipmentsSource(ctx context.Context, cfg *runtimecfg.CustomEndpointConfig, env environment.ServiceEnvironment, _ *AnalyticsShipmentsSourceDependencies) (*AnalyticsShipmentsSource, error) {" / `analyticsservice/internal/app/makers.generated.go:219` "return endpoint.MakeAnalyticsShipmentsSource(ctx, cfg, env, nil)" — `subject:236095e6d1b1 rule:dbc8eaff63e2`
