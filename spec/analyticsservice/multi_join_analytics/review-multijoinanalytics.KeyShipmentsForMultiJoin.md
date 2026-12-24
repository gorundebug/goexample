# Review: KeyShipmentsForMultiJoin

| Field | Value |
|-------|-------|
| Task | `task-multijoinanalytics.KeyShipmentsForMultiJoin.md` |
| Subject | `analyticsservice/internal/functions/multijoinanalytics/keyshipmentsformultijoin.go` |
| Identity | `analyticsservice/golang/multijoinanalytics/KeyShipmentsForMultiJoin/operator` |

- [x] SA-MAKER-003 — ok — `analyticsservice/internal/functions/multijoinanalytics/keyshipmentsformultijoin.go:32` "func MakeKeyShipmentsForMultiJoin(ctx context.Context, cfg *runtimecfg.KeyByStreamConfig, env environment.ServiceEnvironment, _ *KeyShipmentsForMultiJoinDependencies) (*KeyShipmentsForMultiJoin, error) {" / `analyticsservice/internal/functions/multijoinanalytics/keyshipmentsformultijoin.go:30` "type KeyShipmentsForMultiJoinDependencies struct{}" / `analyticsservice/internal/functions/multijoinanalytics/keyshipmentsformultijoin.go:33` "return &KeyShipmentsForMultiJoin{}, nil" — `subject:d78c9a36ff23 rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `analyticsservice/internal/functions/multijoinanalytics/keyshipmentsformultijoin.go:32` "func MakeKeyShipmentsForMultiJoin(ctx context.Context, cfg *runtimecfg.KeyByStreamConfig, env environment.ServiceEnvironment, _ *KeyShipmentsForMultiJoinDependencies) (*KeyShipmentsForMultiJoin, error) {" / `analyticsservice/internal/app/makers.generated.go:122` "return multijoinanalytics.MakeKeyShipmentsForMultiJoin(ctx, cfg, env, nil)" — `subject:d78c9a36ff23 rule:dbc8eaff63e2`
