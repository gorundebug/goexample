# Review: JoinOrderPaymentAnalytics

| Field | Value |
|-------|-------|
| Task | `task-joinanalytics.JoinOrderPaymentAnalytics.md` |
| Subject | `analyticsservice/internal/functions/joinanalytics/joinorderpaymentanalytics.go` |
| Identity | `analyticsservice/golang/joinanalytics/JoinOrderPaymentAnalytics/operator` |

- [x] SA-MAKER-003 — ok — `analyticsservice/internal/functions/joinanalytics/joinorderpaymentanalytics.go:40` "func MakeJoinOrderPaymentAnalytics(ctx context.Context, cfg *runtimecfg.JoinStreamConfig, env environment.ServiceEnvironment, _ *JoinOrderPaymentAnalyticsDependencies) (*JoinOrderPaymentAnalytics, error) {" / `analyticsservice/internal/functions/joinanalytics/joinorderpaymentanalytics.go:35` "type JoinOrderPaymentAnalyticsDependencies struct{}" / `analyticsservice/internal/functions/joinanalytics/joinorderpaymentanalytics.go:41` "return &JoinOrderPaymentAnalytics{}, nil" — `subject:fbbc24d95b4d rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `analyticsservice/internal/functions/joinanalytics/joinorderpaymentanalytics.go:40` "func MakeJoinOrderPaymentAnalytics(ctx context.Context, cfg *runtimecfg.JoinStreamConfig, env environment.ServiceEnvironment, _ *JoinOrderPaymentAnalyticsDependencies) (*JoinOrderPaymentAnalytics, error) {" / `analyticsservice/internal/app/makers.generated.go:106` "return joinanalytics.MakeJoinOrderPaymentAnalytics(ctx, cfg, env, nil)" — `subject:fbbc24d95b4d rule:dbc8eaff63e2`
