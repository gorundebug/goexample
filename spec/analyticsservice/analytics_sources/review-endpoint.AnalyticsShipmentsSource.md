# Review: AnalyticsShipmentsSource

| Field | Value |
|-------|-------|
| Task | `task-endpoint.AnalyticsShipmentsSource.md` |
| Subject | `analyticsservice/internal/functions/endpoint/analyticsshipmentssource.go` |
| Identity | `analyticsservice/golang/endpoint/AnalyticsShipmentsSource/source` |

- [x] SA-MAKER-003 — ok — `analyticsservice/internal/functions/endpoint/analyticsshipmentssource.go:104` "func MakeAnalyticsShipmentsSource(ctx context.Context, cfg *runtimecfg.CustomEndpointConfig, env environment.ServiceEnvironment, _ *AnalyticsShipmentsSourceDependencies) (*AnalyticsShipmentsSource, error) {" / `analyticsservice/internal/functions/endpoint/analyticsshipmentssource.go:97` "type AnalyticsShipmentsSourceDependencies struct{}" / `analyticsservice/internal/functions/endpoint/analyticsshipmentssource.go:105` "return &AnalyticsShipmentsSource{}, nil" — `subject:a245dceda513 rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `analyticsservice/internal/functions/endpoint/analyticsshipmentssource.go:104` "func MakeAnalyticsShipmentsSource(ctx context.Context, cfg *runtimecfg.CustomEndpointConfig, env environment.ServiceEnvironment, _ *AnalyticsShipmentsSourceDependencies) (*AnalyticsShipmentsSource, error) {" / `analyticsservice/internal/app/makers.generated.go:219` "return endpoint.MakeAnalyticsShipmentsSource(ctx, cfg, env, nil)" — `subject:a245dceda513 rule:dbc8eaff63e2`
- [x] SA-TEST-001 — ok — `analyticsservice/internal/functions/endpoint/local_sources_test.go:50` "require.Equal(t, expected, produced)" — "local_sources_test.go — current: checks the exact events produced by this source, their collection before Done and the lifecycle; only a stub comment was removed from the source." — `subject:cd6cfadbc7b3 rule:0216d2d38799`
- [x] SA-TASK-006 — ok — `analyticsservice/internal/functions/endpoint/analyticsshipmentssource.go:37` "Value: 30," / `analyticsservice/internal/functions/endpoint/analyticsshipmentssource.go:42` "Value: 3," — "Nothing described is missing: both events have the described keys and values." — `subject:d640dc7dc0ce rule:c2d8f85e0cd8`
