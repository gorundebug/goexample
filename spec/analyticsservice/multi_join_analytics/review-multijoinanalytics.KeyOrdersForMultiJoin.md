# Review: KeyOrdersForMultiJoin

| Field | Value |
|-------|-------|
| Task | `task-multijoinanalytics.KeyOrdersForMultiJoin.md` |
| Subject | `analyticsservice/internal/functions/multijoinanalytics/keyordersformultijoin.go` |
| Identity | `analyticsservice/golang/multijoinanalytics/KeyOrdersForMultiJoin/operator` |

- [x] SA-MAKER-003 — ok — `analyticsservice/internal/functions/multijoinanalytics/keyordersformultijoin.go:32` "func MakeKeyOrdersForMultiJoin(ctx context.Context, cfg *runtimecfg.KeyByStreamConfig, env environment.ServiceEnvironment, _ *KeyOrdersForMultiJoinDependencies) (*KeyOrdersForMultiJoin, error) {" / `analyticsservice/internal/functions/multijoinanalytics/keyordersformultijoin.go:30` "type KeyOrdersForMultiJoinDependencies struct{}" / `analyticsservice/internal/functions/multijoinanalytics/keyordersformultijoin.go:33` "return &KeyOrdersForMultiJoin{}, nil" — `subject:40ee792570d2 rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `analyticsservice/internal/functions/multijoinanalytics/keyordersformultijoin.go:32` "func MakeKeyOrdersForMultiJoin(ctx context.Context, cfg *runtimecfg.KeyByStreamConfig, env environment.ServiceEnvironment, _ *KeyOrdersForMultiJoinDependencies) (*KeyOrdersForMultiJoin, error) {" / `analyticsservice/internal/app/makers.generated.go:90` "return multijoinanalytics.MakeKeyOrdersForMultiJoin(ctx, cfg, env, nil)" — `subject:40ee792570d2 rule:dbc8eaff63e2`
