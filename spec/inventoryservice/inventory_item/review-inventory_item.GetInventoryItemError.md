# Review: GetInventoryItemError

| Field | Value |
|-------|-------|
| Task | `task-inventory_item.GetInventoryItemError.md` |
| Subject | `inventoryservice/internal/functions/inventoryItem/getinventoryitemerror.go` |
| Identity | `inventoryservice/golang/inventoryItem/GetInventoryItemError/operator` |

- [x] SA-MAKER-003 — ok — `inventoryservice/internal/functions/inventoryItem/getinventoryitemerror.go:42` "func MakeGetInventoryItemError(ctx context.Context, cfg *runtimecfg.MapStreamConfig, env environment.ServiceEnvironment, _ *GetInventoryItemErrorDependencies) (*GetInventoryItemError, error) {" / `inventoryservice/internal/functions/inventoryItem/getinventoryitemerror.go:37` "type GetInventoryItemErrorDependencies struct{}" / `inventoryservice/internal/functions/inventoryItem/getinventoryitemerror.go:43` "return &GetInventoryItemError{}, nil" — `subject:aaf51e82ae91 rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `inventoryservice/internal/functions/inventoryItem/getinventoryitemerror.go:42` "func MakeGetInventoryItemError(ctx context.Context, cfg *runtimecfg.MapStreamConfig, env environment.ServiceEnvironment, _ *GetInventoryItemErrorDependencies) (*GetInventoryItemError, error) {" / `inventoryservice/internal/app/makers.generated.go:78` "return inventoryItem.MakeGetInventoryItemError(ctx, cfg, env, nil)" — `subject:aaf51e82ae91 rule:dbc8eaff63e2`
