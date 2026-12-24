# Review: AnalyticsPaymentsSource

| Field | Value |
|-------|-------|
| Task | `task-endpoint.AnalyticsPaymentsSource.md` |
| Subject | `analyticsservice/internal/functions/endpoint/analyticspaymentssource.go` |
| Identity | `analyticsservice/golang/endpoint/AnalyticsPaymentsSource/source` |

- [x] SA-MAKER-003 — ok — `analyticsservice/internal/functions/endpoint/analyticspaymentssource.go:105` "func MakeAnalyticsPaymentsSource(ctx context.Context, cfg *runtimecfg.CustomEndpointConfig, env environment.ServiceEnvironment, _ *AnalyticsPaymentsSourceDependencies) (*AnalyticsPaymentsSource, error) {" / `analyticsservice/internal/functions/endpoint/analyticspaymentssource.go:103` "type AnalyticsPaymentsSourceDependencies struct{}" / `analyticsservice/internal/functions/endpoint/analyticspaymentssource.go:106` "return &AnalyticsPaymentsSource{}, nil" — `subject:f45d309af2ca rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `analyticsservice/internal/functions/endpoint/analyticspaymentssource.go:105` "func MakeAnalyticsPaymentsSource(ctx context.Context, cfg *runtimecfg.CustomEndpointConfig, env environment.ServiceEnvironment, _ *AnalyticsPaymentsSourceDependencies) (*AnalyticsPaymentsSource, error) {" / `analyticsservice/internal/app/makers.generated.go:211` "return endpoint.MakeAnalyticsPaymentsSource(ctx, cfg, env, nil)" — `subject:f45d309af2ca rule:dbc8eaff63e2`
