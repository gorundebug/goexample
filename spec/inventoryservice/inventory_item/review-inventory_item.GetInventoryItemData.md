# Review: GetInventoryItemData

| Field | Value |
|-------|-------|
| Task | `task-inventory_item.GetInventoryItemData.md` |
| Subject | `inventoryservice/internal/functions/inventoryItem/getinventoryitemdata.go` |
| Identity | `inventoryservice/golang/inventoryItem/GetInventoryItemData/operator` |

- [x] SA-MAKER-003 — ok — `inventoryservice/internal/functions/inventoryItem/getinventoryitemdata.go:65` "func MakeGetInventoryItemData(ctx context.Context, cfg *runtimecfg.ProcessStreamConfig, env environment.ServiceEnvironment, _ *GetInventoryItemDataDependencies) (*GetInventoryItemData, error) {" / `inventoryservice/internal/functions/inventoryItem/getinventoryitemdata.go:62` "type GetInventoryItemDataDependencies struct{}" / `inventoryservice/internal/functions/inventoryItem/getinventoryitemdata.go:66` "return &GetInventoryItemData{" — `subject:14cd7bbc18e7 rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `inventoryservice/internal/functions/inventoryItem/getinventoryitemdata.go:65` "func MakeGetInventoryItemData(ctx context.Context, cfg *runtimecfg.ProcessStreamConfig, env environment.ServiceEnvironment, _ *GetInventoryItemDataDependencies) (*GetInventoryItemData, error) {" / `inventoryservice/internal/app/makers.generated.go:70` "return inventoryItem.MakeGetInventoryItemData(ctx, cfg, env, nil)" — `subject:14cd7bbc18e7 rule:dbc8eaff63e2`
- [x] SA-TEST-001 — ok — `inventoryservice/internal/functions/inventoryItem/getinventoryitemdata_test.go:124` "assert.EqualValues(t, 15, rejected.Load())" — "getinventoryitemdata_test.go — updated: the complete result and the remaining stock are now compared, new cases check an unknown SKU, the documented initial stock and that concurrent orders do not overdraw it." — `subject:7fbf8b0aaaf0 rule:0216d2d38799`
- [x] SA-TASK-006 — ok — `inventoryservice/internal/functions/inventoryItem/getinventoryitemdata.go:36` "if stock.CompareAndSwap(available, available-quantity) {" / `inventoryservice/internal/functions/inventoryItem/getinventoryitemdata.go:70` "\"SKU-003\": atomicInt64(25)," — "Nothing described is missing: the reservation is atomic, both outcomes carry the described quantity and the initial stock matches. OUT_OF_STOCK is set by GetInventoryItemError from the failure emitted here." — `subject:335ddfaa7552 rule:c2d8f85e0cd8`
