# Review: AnalyticsOrdersSource

| Field | Value |
|-------|-------|
| Task | `task-endpoint.AnalyticsOrdersSource.md` |
| Subject | `analyticsservice/internal/functions/endpoint/analyticsorderssource.go` |
| Identity | `analyticsservice/golang/endpoint/AnalyticsOrdersSource/source` |

- [x] SA-MAKER-003 — ok — `analyticsservice/internal/functions/endpoint/analyticsorderssource.go:105` "func MakeAnalyticsOrdersSource(ctx context.Context, cfg *runtimecfg.CustomEndpointConfig, env environment.ServiceEnvironment, _ *AnalyticsOrdersSourceDependencies) (*AnalyticsOrdersSource, error) {" / `analyticsservice/internal/functions/endpoint/analyticsorderssource.go:103` "type AnalyticsOrdersSourceDependencies struct{}" / `analyticsservice/internal/functions/endpoint/analyticsorderssource.go:106` "return &AnalyticsOrdersSource{}, nil" — `subject:3e526d8ab4fb rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `analyticsservice/internal/functions/endpoint/analyticsorderssource.go:105` "func MakeAnalyticsOrdersSource(ctx context.Context, cfg *runtimecfg.CustomEndpointConfig, env environment.ServiceEnvironment, _ *AnalyticsOrdersSourceDependencies) (*AnalyticsOrdersSource, error) {" / `analyticsservice/internal/app/makers.generated.go:203` "return endpoint.MakeAnalyticsOrdersSource(ctx, cfg, env, nil)" — `subject:3e526d8ab4fb rule:dbc8eaff63e2`
