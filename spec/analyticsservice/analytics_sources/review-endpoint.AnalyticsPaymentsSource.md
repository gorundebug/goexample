# Review: AnalyticsPaymentsSource

| Field | Value |
|-------|-------|
| Task | `task-endpoint.AnalyticsPaymentsSource.md` |
| Subject | `analyticsservice/internal/functions/endpoint/analyticspaymentssource.go` |
| Identity | `analyticsservice/golang/endpoint/AnalyticsPaymentsSource/source` |

- [x] SA-MAKER-003 — ok — `analyticsservice/internal/functions/endpoint/analyticspaymentssource.go:104` "func MakeAnalyticsPaymentsSource(ctx context.Context, cfg *runtimecfg.CustomEndpointConfig, env environment.ServiceEnvironment, _ *AnalyticsPaymentsSourceDependencies) (*AnalyticsPaymentsSource, error) {" / `analyticsservice/internal/functions/endpoint/analyticspaymentssource.go:97` "type AnalyticsPaymentsSourceDependencies struct{}" / `analyticsservice/internal/functions/endpoint/analyticspaymentssource.go:105` "return &AnalyticsPaymentsSource{}, nil" — `subject:5a94ea41017f rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `analyticsservice/internal/functions/endpoint/analyticspaymentssource.go:104` "func MakeAnalyticsPaymentsSource(ctx context.Context, cfg *runtimecfg.CustomEndpointConfig, env environment.ServiceEnvironment, _ *AnalyticsPaymentsSourceDependencies) (*AnalyticsPaymentsSource, error) {" / `analyticsservice/internal/app/makers.generated.go:211` "return endpoint.MakeAnalyticsPaymentsSource(ctx, cfg, env, nil)" — `subject:5a94ea41017f rule:dbc8eaff63e2`
- [x] SA-TEST-001 — ok — `analyticsservice/internal/functions/endpoint/local_sources_test.go:50` "require.Equal(t, expected, produced)" — "local_sources_test.go — current: checks the exact events produced by this source, their collection before Done and the lifecycle; only a stub comment was removed from the source." — `subject:99f3c2bf16f7 rule:0216d2d38799`
- [x] SA-TASK-006 — ok — `analyticsservice/internal/functions/endpoint/analyticspaymentssource.go:37` "Value: 20," / `analyticsservice/internal/functions/endpoint/analyticspaymentssource.go:42` "Value: 2," — "Nothing described is missing: both events have the described keys and values." — `subject:2ef9d86fd155 rule:c2d8f85e0cd8`
