# Review: InvokeAnalyticsSubstream

| Field | Value |
|-------|-------|
| Task | `task-substreamanalytics.InvokeAnalyticsSubstream.md` |
| Subject | `analyticsservice/internal/functions/substreamanalytics/invokeanalyticssubstream.go` |
| Identity | `analyticsservice/golang/substreamanalytics/InvokeAnalyticsSubstream/operator` |

- [x] SA-MAKER-003 — ok — `analyticsservice/internal/functions/substreamanalytics/invokeanalyticssubstream.go:38` "func MakeInvokeAnalyticsSubstream(ctx context.Context, cfg *runtimecfg.MapStreamConfig, env environment.ServiceEnvironment, dependencies *InvokeAnalyticsSubstreamDependencies) (*InvokeAnalyticsSubstream, error) {" / `analyticsservice/internal/functions/substreamanalytics/invokeanalyticssubstream.go:39` "if dependencies == nil || dependencies.AnalyzeAnalyticsSubstream == nil {" / `analyticsservice/internal/app/service.go:135` "return substreamanalytics.MakeInvokeAnalyticsSubstream(ctx, cfg, env, &substreamanalytics.InvokeAnalyticsSubstreamDependencies{" / `analyticsservice/internal/app/service.go:136` "AnalyzeAnalyticsSubstream: s.AnalyzeAnalyticsSubstream()," — `subject:aef48c0bdd49 rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `analyticsservice/internal/functions/substreamanalytics/invokeanalyticssubstream.go:38` "func MakeInvokeAnalyticsSubstream(ctx context.Context, cfg *runtimecfg.MapStreamConfig, env environment.ServiceEnvironment, dependencies *InvokeAnalyticsSubstreamDependencies) (*InvokeAnalyticsSubstream, error) {" / `analyticsservice/internal/app/service.go:135` "return substreamanalytics.MakeInvokeAnalyticsSubstream(ctx, cfg, env, &substreamanalytics.InvokeAnalyticsSubstreamDependencies{" / `analyticsservice/internal/app/service.go:136` "AnalyzeAnalyticsSubstream: s.AnalyzeAnalyticsSubstream()," — `subject:aef48c0bdd49 rule:dbc8eaff63e2`
