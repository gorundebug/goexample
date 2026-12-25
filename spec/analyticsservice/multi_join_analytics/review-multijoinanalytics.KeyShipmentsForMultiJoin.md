# Review: KeyShipmentsForMultiJoin

| Field | Value |
|-------|-------|
| Task | `task-multijoinanalytics.KeyShipmentsForMultiJoin.md` |
| Subject | `analyticsservice/internal/functions/multijoinanalytics/keyshipmentsformultijoin.go` |
| Identity | `analyticsservice/golang/multijoinanalytics/KeyShipmentsForMultiJoin/operator` |

- [x] SA-MAKER-003 — ok — `analyticsservice/internal/functions/multijoinanalytics/keyshipmentsformultijoin.go:33` "func MakeKeyShipmentsForMultiJoin(ctx context.Context, cfg *runtimecfg.KeyByStreamConfig, env environment.ServiceEnvironment, _ *KeyShipmentsForMultiJoinDependencies) (*KeyShipmentsForMultiJoin, error) {" / `analyticsservice/internal/functions/multijoinanalytics/keyshipmentsformultijoin.go:28` "type KeyShipmentsForMultiJoinDependencies struct{}" / `analyticsservice/internal/functions/multijoinanalytics/keyshipmentsformultijoin.go:34` "return &KeyShipmentsForMultiJoin{}, nil" — `subject:46c97f6413a5 rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `analyticsservice/internal/functions/multijoinanalytics/keyshipmentsformultijoin.go:33` "func MakeKeyShipmentsForMultiJoin(ctx context.Context, cfg *runtimecfg.KeyByStreamConfig, env environment.ServiceEnvironment, _ *KeyShipmentsForMultiJoinDependencies) (*KeyShipmentsForMultiJoin, error) {" / `analyticsservice/internal/app/makers.generated.go:122` "return multijoinanalytics.MakeKeyShipmentsForMultiJoin(ctx, cfg, env, nil)" — `subject:46c97f6413a5 rule:dbc8eaff63e2`
