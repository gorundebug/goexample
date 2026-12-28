# Review: KeyPaymentsForJoin

| Field | Value |
|-------|-------|
| Task | `task-joinanalytics.KeyPaymentsForJoin.md` |
| Subject | `analyticsservice/internal/functions/joinanalytics/keypaymentsforjoin.go` |
| Identity | `analyticsservice/golang/joinanalytics/KeyPaymentsForJoin/operator` |

- [x] SA-MAKER-003 — ok — `analyticsservice/internal/functions/joinanalytics/keypaymentsforjoin.go:36` "func MakeKeyPaymentsForJoin(ctx context.Context, cfg *runtimecfg.KeyByStreamConfig, env environment.ServiceEnvironment, _ *KeyPaymentsForJoinDependencies) (*KeyPaymentsForJoin, error) {" / `analyticsservice/internal/functions/joinanalytics/keypaymentsforjoin.go:31` "type KeyPaymentsForJoinDependencies struct{}" / `analyticsservice/internal/functions/joinanalytics/keypaymentsforjoin.go:37` "return &KeyPaymentsForJoin{}, nil" — `subject:4a6a7070e9f7 rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `analyticsservice/internal/functions/joinanalytics/keypaymentsforjoin.go:36` "func MakeKeyPaymentsForJoin(ctx context.Context, cfg *runtimecfg.KeyByStreamConfig, env environment.ServiceEnvironment, _ *KeyPaymentsForJoinDependencies) (*KeyPaymentsForJoin, error) {" / `analyticsservice/internal/app/makers.generated.go:98` "return joinanalytics.MakeKeyPaymentsForJoin(ctx, cfg, env, nil)" — `subject:4a6a7070e9f7 rule:dbc8eaff63e2`
- [x] SA-TEST-001 — ok — `analyticsservice/internal/functions/joinanalytics/keypaymentsforjoin_test.go:21` "require.Equal(t, value.Key, result.Key)" — "keypaymentsforjoin_test.go — current: checks the key, the same value instance, the context and exactly one output." — `subject:d8ef848497f0 rule:0216d2d38799`
- [x] SA-TASK-006 — ok — `analyticsservice/internal/functions/joinanalytics/keypaymentsforjoin.go:25` "Key:   value.Key," / `analyticsservice/internal/functions/joinanalytics/keypaymentsforjoin.go:26` "Value: value," — "Nothing described is missing: the event is keyed by its correlation key and passed on as it is." — `subject:d5cf5cd9d3a6 rule:c2d8f85e0cd8`
