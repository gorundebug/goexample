# Review: GetInventoryItemError

| Field | Value |
|-------|-------|
| Task | `task-inventory_item.GetInventoryItemError.md` |
| Subject | `inventoryservice/internal/functions/inventoryItem/getinventoryitemerror.go` |
| Identity | `inventoryservice/golang/inventoryItem/GetInventoryItemError/operator` |

- [x] SA-MAKER-003 — ok — `inventoryservice/internal/functions/inventoryItem/getinventoryitemerror.go:48` "func MakeGetInventoryItemError(ctx context.Context, cfg *runtimecfg.MapStreamConfig, env environment.ServiceEnvironment, _ *GetInventoryItemErrorDependencies) (*GetInventoryItemError, error) {" / `inventoryservice/internal/functions/inventoryItem/getinventoryitemerror.go:43` "type GetInventoryItemErrorDependencies struct{}" / `inventoryservice/internal/functions/inventoryItem/getinventoryitemerror.go:49` "return &GetInventoryItemError{}, nil" — `subject:b7acfabf4782 rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `inventoryservice/internal/functions/inventoryItem/getinventoryitemerror.go:48` "func MakeGetInventoryItemError(ctx context.Context, cfg *runtimecfg.MapStreamConfig, env environment.ServiceEnvironment, _ *GetInventoryItemErrorDependencies) (*GetInventoryItemError, error) {" / `inventoryservice/internal/app/makers.generated.go:78` "return inventoryItem.MakeGetInventoryItemError(ctx, cfg, env, nil)" — `subject:b7acfabf4782 rule:dbc8eaff63e2`
- [x] SA-TEST-001 — ok — `inventoryservice/internal/functions/inventoryItem/getinventoryitemerror_test.go:27` "assert.Equal(t, []*types.OrderItemResult{{" — "getinventoryitemerror_test.go — updated: the description now states the required available quantity; the assertion compares the complete failed result." — `subject:0b402b280c04 rule:0216d2d38799`
- [x] SA-TASK-006 — ok — `inventoryservice/internal/functions/inventoryItem/getinventoryitemerror.go:36` "Status:       \"OUT_OF_STOCK\"," / `inventoryservice/internal/functions/inventoryItem/getinventoryitemerror.go:38` "Error:        \"inventory is out of stock\"," — "Nothing described is missing: identity, quantities, price, status and message are filled. The description promised to preserve a failure message that the input does not have; it was corrected in the model." — `subject:b8e02c450f46 rule:c2d8f85e0cd8`
