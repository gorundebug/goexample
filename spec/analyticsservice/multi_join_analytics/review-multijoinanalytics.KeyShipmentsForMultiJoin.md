# Review: KeyShipmentsForMultiJoin

| Field | Value |
|-------|-------|
| Task | `task-multijoinanalytics.KeyShipmentsForMultiJoin.md` |
| Subject | `analyticsservice/internal/functions/multijoinanalytics/keyshipmentsformultijoin.go` |
| Identity | `analyticsservice/golang/multijoinanalytics/KeyShipmentsForMultiJoin/operator` |

- [x] SA-MAKER-003 — ok — `analyticsservice/internal/functions/multijoinanalytics/keyshipmentsformultijoin.go:36` "func MakeKeyShipmentsForMultiJoin(ctx context.Context, cfg *runtimecfg.KeyByStreamConfig, env environment.ServiceEnvironment, _ *KeyShipmentsForMultiJoinDependencies) (*KeyShipmentsForMultiJoin, error) {" / `analyticsservice/internal/functions/multijoinanalytics/keyshipmentsformultijoin.go:31` "type KeyShipmentsForMultiJoinDependencies struct{}" / `analyticsservice/internal/functions/multijoinanalytics/keyshipmentsformultijoin.go:37` "return &KeyShipmentsForMultiJoin{}, nil" — `subject:00d4de073c31 rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `analyticsservice/internal/functions/multijoinanalytics/keyshipmentsformultijoin.go:36` "func MakeKeyShipmentsForMultiJoin(ctx context.Context, cfg *runtimecfg.KeyByStreamConfig, env environment.ServiceEnvironment, _ *KeyShipmentsForMultiJoinDependencies) (*KeyShipmentsForMultiJoin, error) {" / `analyticsservice/internal/app/makers.generated.go:122` "return multijoinanalytics.MakeKeyShipmentsForMultiJoin(ctx, cfg, env, nil)" — `subject:00d4de073c31 rule:dbc8eaff63e2`
- [x] SA-TEST-001 — ok — `analyticsservice/internal/functions/multijoinanalytics/keyshipmentsformultijoin_test.go:21` "require.Equal(t, value.Key, result.Key)" — "keyshipmentsformultijoin_test.go — current: checks the key, the same value instance, the context and exactly one output." — `subject:22cbcddc4214 rule:0216d2d38799`
- [x] SA-TASK-006 — ok — `analyticsservice/internal/functions/multijoinanalytics/keyshipmentsformultijoin.go:25` "Key:   value.Key," / `analyticsservice/internal/functions/multijoinanalytics/keyshipmentsformultijoin.go:26` "Value: value," — "Nothing described is missing: the event is keyed by its correlation key and passed on as it is." — `subject:ba897d99484b rule:c2d8f85e0cd8`
