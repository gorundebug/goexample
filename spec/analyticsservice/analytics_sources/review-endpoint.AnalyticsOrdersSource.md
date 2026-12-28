# Review: AnalyticsOrdersSource

| Field | Value |
|-------|-------|
| Task | `task-endpoint.AnalyticsOrdersSource.md` |
| Subject | `analyticsservice/internal/functions/endpoint/analyticsorderssource.go` |
| Identity | `analyticsservice/golang/endpoint/AnalyticsOrdersSource/source` |

- [x] SA-MAKER-003 — ok — `analyticsservice/internal/functions/endpoint/analyticsorderssource.go:104` "func MakeAnalyticsOrdersSource(ctx context.Context, cfg *runtimecfg.CustomEndpointConfig, env environment.ServiceEnvironment, _ *AnalyticsOrdersSourceDependencies) (*AnalyticsOrdersSource, error) {" / `analyticsservice/internal/functions/endpoint/analyticsorderssource.go:97` "type AnalyticsOrdersSourceDependencies struct{}" / `analyticsservice/internal/functions/endpoint/analyticsorderssource.go:105` "return &AnalyticsOrdersSource{}, nil" — `subject:61d28e9d8a96 rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `analyticsservice/internal/functions/endpoint/analyticsorderssource.go:104` "func MakeAnalyticsOrdersSource(ctx context.Context, cfg *runtimecfg.CustomEndpointConfig, env environment.ServiceEnvironment, _ *AnalyticsOrdersSourceDependencies) (*AnalyticsOrdersSource, error) {" / `analyticsservice/internal/app/makers.generated.go:203` "return endpoint.MakeAnalyticsOrdersSource(ctx, cfg, env, nil)" — `subject:61d28e9d8a96 rule:dbc8eaff63e2`
- [x] SA-TEST-001 — ok — `analyticsservice/internal/functions/endpoint/local_sources_test.go:50` "require.Equal(t, expected, produced)" — "local_sources_test.go — current: checks the exact events produced by this source, their collection before Done and the lifecycle; only a stub comment was removed from the source." — `subject:1ec3a29dd8c8 rule:0216d2d38799`
- [x] SA-TASK-006 — ok — `analyticsservice/internal/functions/endpoint/analyticsorderssource.go:37` "Value: 10," / `analyticsservice/internal/functions/endpoint/analyticsorderssource.go:42` "Value: 1," — "Nothing described is missing: both events have the described keys and values." — `subject:f5ac40178e8c rule:c2d8f85e0cd8`
