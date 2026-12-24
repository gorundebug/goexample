# Review: KeyOrdersForJoin

| Field | Value |
|-------|-------|
| Task | `task-joinanalytics.KeyOrdersForJoin.md` |
| Subject | `analyticsservice/internal/functions/joinanalytics/keyordersforjoin.go` |
| Identity | `analyticsservice/golang/joinanalytics/KeyOrdersForJoin/operator` |

- [x] SA-MAKER-003 — ok — `analyticsservice/internal/functions/joinanalytics/keyordersforjoin.go:32` "func MakeKeyOrdersForJoin(ctx context.Context, cfg *runtimecfg.KeyByStreamConfig, env environment.ServiceEnvironment, _ *KeyOrdersForJoinDependencies) (*KeyOrdersForJoin, error) {" / `analyticsservice/internal/functions/joinanalytics/keyordersforjoin.go:30` "type KeyOrdersForJoinDependencies struct{}" / `analyticsservice/internal/functions/joinanalytics/keyordersforjoin.go:33` "return &KeyOrdersForJoin{}, nil" — `subject:3f16dee18042 rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `analyticsservice/internal/functions/joinanalytics/keyordersforjoin.go:32` "func MakeKeyOrdersForJoin(ctx context.Context, cfg *runtimecfg.KeyByStreamConfig, env environment.ServiceEnvironment, _ *KeyOrdersForJoinDependencies) (*KeyOrdersForJoin, error) {" / `analyticsservice/internal/app/makers.generated.go:82` "return joinanalytics.MakeKeyOrdersForJoin(ctx, cfg, env, nil)" — `subject:3f16dee18042 rule:dbc8eaff63e2`
