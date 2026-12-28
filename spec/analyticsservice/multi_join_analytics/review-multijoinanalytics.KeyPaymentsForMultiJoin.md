# Review: KeyPaymentsForMultiJoin

| Field | Value |
|-------|-------|
| Task | `task-multijoinanalytics.KeyPaymentsForMultiJoin.md` |
| Subject | `analyticsservice/internal/functions/multijoinanalytics/keypaymentsformultijoin.go` |
| Identity | `analyticsservice/golang/multijoinanalytics/KeyPaymentsForMultiJoin/operator` |

- [x] SA-MAKER-003 — ok — `analyticsservice/internal/functions/multijoinanalytics/keypaymentsformultijoin.go:36` "func MakeKeyPaymentsForMultiJoin(ctx context.Context, cfg *runtimecfg.KeyByStreamConfig, env environment.ServiceEnvironment, _ *KeyPaymentsForMultiJoinDependencies) (*KeyPaymentsForMultiJoin, error) {" / `analyticsservice/internal/functions/multijoinanalytics/keypaymentsformultijoin.go:31` "type KeyPaymentsForMultiJoinDependencies struct{}" / `analyticsservice/internal/functions/multijoinanalytics/keypaymentsformultijoin.go:37` "return &KeyPaymentsForMultiJoin{}, nil" — `subject:8809aaf7d07a rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `analyticsservice/internal/functions/multijoinanalytics/keypaymentsformultijoin.go:36` "func MakeKeyPaymentsForMultiJoin(ctx context.Context, cfg *runtimecfg.KeyByStreamConfig, env environment.ServiceEnvironment, _ *KeyPaymentsForMultiJoinDependencies) (*KeyPaymentsForMultiJoin, error) {" / `analyticsservice/internal/app/makers.generated.go:114` "return multijoinanalytics.MakeKeyPaymentsForMultiJoin(ctx, cfg, env, nil)" — `subject:8809aaf7d07a rule:dbc8eaff63e2`
- [x] SA-TEST-001 — ok — `analyticsservice/internal/functions/multijoinanalytics/keypaymentsformultijoin_test.go:21` "require.Equal(t, value.Key, result.Key)" — "keypaymentsformultijoin_test.go — current: checks the key, the same value instance, the context and exactly one output." — `subject:0184d1e62292 rule:0216d2d38799`
- [x] SA-TASK-006 — ok — `analyticsservice/internal/functions/multijoinanalytics/keypaymentsformultijoin.go:25` "Key:   value.Key," / `analyticsservice/internal/functions/multijoinanalytics/keypaymentsformultijoin.go:26` "Value: value," — "Nothing described is missing: the event is keyed by its correlation key and passed on as it is." — `subject:da66ef6de709 rule:c2d8f85e0cd8`
