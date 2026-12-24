# Review: RouteAnalyticsResult

| Field | Value |
|-------|-------|
| Task | `task-multijoinanalytics.RouteAnalyticsResult.md` |
| Subject | `analyticsservice/internal/functions/multijoinanalytics/routeanalyticsresult.go` |
| Identity | `analyticsservice/golang/multijoinanalytics/RouteAnalyticsResult/operator` |

- [x] SA-MAKER-003 — ok — `analyticsservice/internal/functions/multijoinanalytics/routeanalyticsresult.go:37` "func MakeRouteAnalyticsResult(ctx context.Context, cfg *runtimecfg.CaseStreamConfig, env environment.ServiceEnvironment, _ *RouteAnalyticsResultDependencies) (*RouteAnalyticsResult, error) {" / `analyticsservice/internal/functions/multijoinanalytics/routeanalyticsresult.go:35` "type RouteAnalyticsResultDependencies struct{}" / `analyticsservice/internal/functions/multijoinanalytics/routeanalyticsresult.go:38` "return &RouteAnalyticsResult{}, nil" — `subject:71d2bacff8c9 rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `analyticsservice/internal/functions/multijoinanalytics/routeanalyticsresult.go:37` "func MakeRouteAnalyticsResult(ctx context.Context, cfg *runtimecfg.CaseStreamConfig, env environment.ServiceEnvironment, _ *RouteAnalyticsResultDependencies) (*RouteAnalyticsResult, error) {" / `analyticsservice/internal/app/makers.generated.go:138` "return multijoinanalytics.MakeRouteAnalyticsResult(ctx, cfg, env, nil)" — `subject:71d2bacff8c9 rule:dbc8eaff63e2`
