# Review: AnalyticsOrdersSource

| Field | Value |
|-------|-------|
| Task | `task-endpoint.AnalyticsOrdersSource.md` |
| Subject | `analyticsservice/internal/functions/endpoint/analyticsorderssource.go` |
| Identity | `analyticsservice/golang/endpoint/AnalyticsOrdersSource/source` |

- [x] SA-MAKER-003 — ok — `analyticsservice/internal/functions/endpoint/analyticsorderssource.go:106` "func MakeAnalyticsOrdersSource(ctx context.Context, cfg *runtimecfg.CustomEndpointConfig, env environment.ServiceEnvironment, _ *AnalyticsOrdersSourceDependencies) (*AnalyticsOrdersSource, error) {" / `analyticsservice/internal/functions/endpoint/analyticsorderssource.go:99` "type AnalyticsOrdersSourceDependencies struct{}" / `analyticsservice/internal/functions/endpoint/analyticsorderssource.go:107` "return &AnalyticsOrdersSource{}, nil" — `subject:b62ff3724d84 rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `analyticsservice/internal/functions/endpoint/analyticsorderssource.go:106` "func MakeAnalyticsOrdersSource(ctx context.Context, cfg *runtimecfg.CustomEndpointConfig, env environment.ServiceEnvironment, _ *AnalyticsOrdersSourceDependencies) (*AnalyticsOrdersSource, error) {" / `analyticsservice/internal/app/makers.generated.go:203` "return endpoint.MakeAnalyticsOrdersSource(ctx, cfg, env, nil)" — `subject:b62ff3724d84 rule:dbc8eaff63e2`
