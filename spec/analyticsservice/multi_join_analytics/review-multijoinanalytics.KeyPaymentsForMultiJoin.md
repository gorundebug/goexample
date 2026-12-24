# Review: KeyPaymentsForMultiJoin

| Field | Value |
|-------|-------|
| Task | `task-multijoinanalytics.KeyPaymentsForMultiJoin.md` |
| Subject | `analyticsservice/internal/functions/multijoinanalytics/keypaymentsformultijoin.go` |
| Identity | `analyticsservice/golang/multijoinanalytics/KeyPaymentsForMultiJoin/operator` |

- [x] SA-MAKER-003 — ok — `analyticsservice/internal/functions/multijoinanalytics/keypaymentsformultijoin.go:32` "func MakeKeyPaymentsForMultiJoin(ctx context.Context, cfg *runtimecfg.KeyByStreamConfig, env environment.ServiceEnvironment, _ *KeyPaymentsForMultiJoinDependencies) (*KeyPaymentsForMultiJoin, error) {" / `analyticsservice/internal/functions/multijoinanalytics/keypaymentsformultijoin.go:30` "type KeyPaymentsForMultiJoinDependencies struct{}" / `analyticsservice/internal/functions/multijoinanalytics/keypaymentsformultijoin.go:33` "return &KeyPaymentsForMultiJoin{}, nil" — `subject:ffb4070e9aba rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `analyticsservice/internal/functions/multijoinanalytics/keypaymentsformultijoin.go:32` "func MakeKeyPaymentsForMultiJoin(ctx context.Context, cfg *runtimecfg.KeyByStreamConfig, env environment.ServiceEnvironment, _ *KeyPaymentsForMultiJoinDependencies) (*KeyPaymentsForMultiJoin, error) {" / `analyticsservice/internal/app/makers.generated.go:114` "return multijoinanalytics.MakeKeyPaymentsForMultiJoin(ctx, cfg, env, nil)" — `subject:ffb4070e9aba rule:dbc8eaff63e2`
