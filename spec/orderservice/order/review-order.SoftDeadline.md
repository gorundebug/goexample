# Review: SoftDeadline

| Field | Value |
|-------|-------|
| Task | `task-order.SoftDeadline.md` |
| Subject | `orderservice/internal/functions/order/softdeadline.go` |
| Identity | `orderservice/golang/order/SoftDeadline/operator` |

- [x] SA-MAKER-003 — ok — `orderservice/internal/functions/order/softdeadline.go:46` "func MakeSoftDeadline(ctx context.Context, cfg *runtimecfg.DelayStreamConfig, env environment.ServiceEnvironment, _ *SoftDeadlineDependencies) (*SoftDeadline, error) {" / `orderservice/internal/functions/order/softdeadline.go:42` "type SoftDeadlineDependencies struct{}" / `orderservice/internal/functions/order/softdeadline.go:67` "return f, nil" — `subject:e9057f11835e rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `orderservice/internal/functions/order/softdeadline.go:46` "func MakeSoftDeadline(ctx context.Context, cfg *runtimecfg.DelayStreamConfig, env environment.ServiceEnvironment, _ *SoftDeadlineDependencies) (*SoftDeadline, error) {" / `orderservice/internal/app/makers.generated.go:134` "return order.MakeSoftDeadline(ctx, cfg, env, nil)" — `subject:e9057f11835e rule:dbc8eaff63e2`
- [x] SA-CONFIG-002 — ok — `orderservice/internal/functions/order/softdeadline.go:58` "Verify: func(snapshot *runtimecfg.RuntimeConfig) error { _, err := parseDuration(snapshot); return err }," / `orderservice/internal/functions/order/softdeadline.go:64` "f.durationMillis.Store(duration)" — `subject:a025afc53288 rule:ed0acfa3f233`
