# Review: KeyPaymentsForJoin

| Field | Value |
|-------|-------|
| Task | `task-joinanalytics.KeyPaymentsForJoin.md` |
| Subject | `analyticsservice/internal/functions/joinanalytics/keypaymentsforjoin.go` |
| Identity | `analyticsservice/golang/joinanalytics/KeyPaymentsForJoin/operator` |

- [x] SA-MAKER-003 — ok — `analyticsservice/internal/functions/joinanalytics/keypaymentsforjoin.go:32` "func MakeKeyPaymentsForJoin(ctx context.Context, cfg *runtimecfg.KeyByStreamConfig, env environment.ServiceEnvironment, _ *KeyPaymentsForJoinDependencies) (*KeyPaymentsForJoin, error) {" / `analyticsservice/internal/functions/joinanalytics/keypaymentsforjoin.go:30` "type KeyPaymentsForJoinDependencies struct{}" / `analyticsservice/internal/functions/joinanalytics/keypaymentsforjoin.go:33` "return &KeyPaymentsForJoin{}, nil" — `subject:c63237a0dcf7 rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `analyticsservice/internal/functions/joinanalytics/keypaymentsforjoin.go:32` "func MakeKeyPaymentsForJoin(ctx context.Context, cfg *runtimecfg.KeyByStreamConfig, env environment.ServiceEnvironment, _ *KeyPaymentsForJoinDependencies) (*KeyPaymentsForJoin, error) {" / `analyticsservice/internal/app/makers.generated.go:98` "return joinanalytics.MakeKeyPaymentsForJoin(ctx, cfg, env, nil)" — `subject:c63237a0dcf7 rule:dbc8eaff63e2`
