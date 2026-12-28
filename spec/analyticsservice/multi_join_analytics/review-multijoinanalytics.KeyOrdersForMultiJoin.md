# Review: KeyOrdersForMultiJoin

| Field | Value |
|-------|-------|
| Task | `task-multijoinanalytics.KeyOrdersForMultiJoin.md` |
| Subject | `analyticsservice/internal/functions/multijoinanalytics/keyordersformultijoin.go` |
| Identity | `analyticsservice/golang/multijoinanalytics/KeyOrdersForMultiJoin/operator` |

- [x] SA-MAKER-003 — ok — `analyticsservice/internal/functions/multijoinanalytics/keyordersformultijoin.go:36` "func MakeKeyOrdersForMultiJoin(ctx context.Context, cfg *runtimecfg.KeyByStreamConfig, env environment.ServiceEnvironment, _ *KeyOrdersForMultiJoinDependencies) (*KeyOrdersForMultiJoin, error) {" / `analyticsservice/internal/functions/multijoinanalytics/keyordersformultijoin.go:31` "type KeyOrdersForMultiJoinDependencies struct{}" / `analyticsservice/internal/functions/multijoinanalytics/keyordersformultijoin.go:37` "return &KeyOrdersForMultiJoin{}, nil" — `subject:4e1abeb0469a rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `analyticsservice/internal/functions/multijoinanalytics/keyordersformultijoin.go:36` "func MakeKeyOrdersForMultiJoin(ctx context.Context, cfg *runtimecfg.KeyByStreamConfig, env environment.ServiceEnvironment, _ *KeyOrdersForMultiJoinDependencies) (*KeyOrdersForMultiJoin, error) {" / `analyticsservice/internal/app/makers.generated.go:90` "return multijoinanalytics.MakeKeyOrdersForMultiJoin(ctx, cfg, env, nil)" — `subject:4e1abeb0469a rule:dbc8eaff63e2`
- [x] SA-TEST-001 — ok — `analyticsservice/internal/functions/multijoinanalytics/keyordersformultijoin_test.go:21` "require.Equal(t, value.Key, result.Key)" — "keyordersformultijoin_test.go — current: checks the key, the same value instance, the context and exactly one output." — `subject:a87e3c7e3d59 rule:0216d2d38799`
- [x] SA-TASK-006 — ok — `analyticsservice/internal/functions/multijoinanalytics/keyordersformultijoin.go:25` "Key:   value.Key," / `analyticsservice/internal/functions/multijoinanalytics/keyordersformultijoin.go:26` "Value: value," — "Nothing described is missing: the event is keyed by its correlation key and passed on as it is." — `subject:88262fa70010 rule:c2d8f85e0cd8`
