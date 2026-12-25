# Review: KeyOrdersForMultiJoin

| Field | Value |
|-------|-------|
| Task | `task-multijoinanalytics.KeyOrdersForMultiJoin.md` |
| Subject | `analyticsservice/internal/functions/multijoinanalytics/keyordersformultijoin.go` |
| Identity | `analyticsservice/golang/multijoinanalytics/KeyOrdersForMultiJoin/operator` |

- [x] SA-MAKER-003 — ok — `analyticsservice/internal/functions/multijoinanalytics/keyordersformultijoin.go:33` "func MakeKeyOrdersForMultiJoin(ctx context.Context, cfg *runtimecfg.KeyByStreamConfig, env environment.ServiceEnvironment, _ *KeyOrdersForMultiJoinDependencies) (*KeyOrdersForMultiJoin, error) {" / `analyticsservice/internal/functions/multijoinanalytics/keyordersformultijoin.go:28` "type KeyOrdersForMultiJoinDependencies struct{}" / `analyticsservice/internal/functions/multijoinanalytics/keyordersformultijoin.go:34` "return &KeyOrdersForMultiJoin{}, nil" — `subject:63ec81bd74e9 rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `analyticsservice/internal/functions/multijoinanalytics/keyordersformultijoin.go:33` "func MakeKeyOrdersForMultiJoin(ctx context.Context, cfg *runtimecfg.KeyByStreamConfig, env environment.ServiceEnvironment, _ *KeyOrdersForMultiJoinDependencies) (*KeyOrdersForMultiJoin, error) {" / `analyticsservice/internal/app/makers.generated.go:90` "return multijoinanalytics.MakeKeyOrdersForMultiJoin(ctx, cfg, env, nil)" — `subject:63ec81bd74e9 rule:dbc8eaff63e2`
