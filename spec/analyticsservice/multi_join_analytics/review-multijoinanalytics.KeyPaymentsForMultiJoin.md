# Review: KeyPaymentsForMultiJoin

| Field | Value |
|-------|-------|
| Task | `task-multijoinanalytics.KeyPaymentsForMultiJoin.md` |
| Subject | `analyticsservice/internal/functions/multijoinanalytics/keypaymentsformultijoin.go` |
| Identity | `analyticsservice/golang/multijoinanalytics/KeyPaymentsForMultiJoin/operator` |

- [x] SA-MAKER-003 — ok — `analyticsservice/internal/functions/multijoinanalytics/keypaymentsformultijoin.go:33` "func MakeKeyPaymentsForMultiJoin(ctx context.Context, cfg *runtimecfg.KeyByStreamConfig, env environment.ServiceEnvironment, _ *KeyPaymentsForMultiJoinDependencies) (*KeyPaymentsForMultiJoin, error) {" / `analyticsservice/internal/functions/multijoinanalytics/keypaymentsformultijoin.go:28` "type KeyPaymentsForMultiJoinDependencies struct{}" / `analyticsservice/internal/functions/multijoinanalytics/keypaymentsformultijoin.go:34` "return &KeyPaymentsForMultiJoin{}, nil" — `subject:17ab8bbf1253 rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `analyticsservice/internal/functions/multijoinanalytics/keypaymentsformultijoin.go:33` "func MakeKeyPaymentsForMultiJoin(ctx context.Context, cfg *runtimecfg.KeyByStreamConfig, env environment.ServiceEnvironment, _ *KeyPaymentsForMultiJoinDependencies) (*KeyPaymentsForMultiJoin, error) {" / `analyticsservice/internal/app/makers.generated.go:114` "return multijoinanalytics.MakeKeyPaymentsForMultiJoin(ctx, cfg, env, nil)" — `subject:17ab8bbf1253 rule:dbc8eaff63e2`
