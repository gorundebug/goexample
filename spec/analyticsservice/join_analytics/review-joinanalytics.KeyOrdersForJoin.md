# Review: KeyOrdersForJoin

| Field | Value |
|-------|-------|
| Task | `task-joinanalytics.KeyOrdersForJoin.md` |
| Subject | `analyticsservice/internal/functions/joinanalytics/keyordersforjoin.go` |
| Identity | `analyticsservice/golang/joinanalytics/KeyOrdersForJoin/operator` |

- [x] SA-MAKER-003 — ok — `analyticsservice/internal/functions/joinanalytics/keyordersforjoin.go:36` "func MakeKeyOrdersForJoin(ctx context.Context, cfg *runtimecfg.KeyByStreamConfig, env environment.ServiceEnvironment, _ *KeyOrdersForJoinDependencies) (*KeyOrdersForJoin, error) {" / `analyticsservice/internal/functions/joinanalytics/keyordersforjoin.go:31` "type KeyOrdersForJoinDependencies struct{}" / `analyticsservice/internal/functions/joinanalytics/keyordersforjoin.go:37` "return &KeyOrdersForJoin{}, nil" — `subject:5bdb593b83da rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `analyticsservice/internal/functions/joinanalytics/keyordersforjoin.go:36` "func MakeKeyOrdersForJoin(ctx context.Context, cfg *runtimecfg.KeyByStreamConfig, env environment.ServiceEnvironment, _ *KeyOrdersForJoinDependencies) (*KeyOrdersForJoin, error) {" / `analyticsservice/internal/app/makers.generated.go:82` "return joinanalytics.MakeKeyOrdersForJoin(ctx, cfg, env, nil)" — `subject:5bdb593b83da rule:dbc8eaff63e2`
- [x] SA-TEST-001 — ok — `analyticsservice/internal/functions/joinanalytics/keyordersforjoin_test.go:21` "require.Equal(t, value.Key, result.Key)" — "keyordersforjoin_test.go — current: checks the key, the same value instance, the context and exactly one output." — `subject:361615e02173 rule:0216d2d38799`
- [x] SA-TASK-006 — ok — `analyticsservice/internal/functions/joinanalytics/keyordersforjoin.go:25` "Key:   value.Key," / `analyticsservice/internal/functions/joinanalytics/keyordersforjoin.go:26` "Value: value," — "Nothing described is missing: the event is keyed by its correlation key and passed on as it is." — `subject:a43c04b1720c rule:c2d8f85e0cd8`
