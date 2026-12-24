# Review: GetInventoryItemData

| Field | Value |
|-------|-------|
| Task | `task-inventory_item.GetInventoryItemData.md` |
| Subject | `inventoryservice/internal/functions/inventoryItem/getinventoryitemdata.go` |
| Identity | `inventoryservice/golang/inventoryItem/GetInventoryItemData/operator` |

- [x] SA-MAKER-003 — ok — `inventoryservice/internal/functions/inventoryItem/getinventoryitemdata.go:55` "func MakeGetInventoryItemData(ctx context.Context, cfg *runtimecfg.ProcessStreamConfig, env environment.ServiceEnvironment, _ *GetInventoryItemDataDependencies) (*GetInventoryItemData, error) {" / `inventoryservice/internal/functions/inventoryItem/getinventoryitemdata.go:53` "type GetInventoryItemDataDependencies struct{}" / `inventoryservice/internal/functions/inventoryItem/getinventoryitemdata.go:56` "return &GetInventoryItemData{" — `subject:4fcc6da9fd38 rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `inventoryservice/internal/functions/inventoryItem/getinventoryitemdata.go:55` "func MakeGetInventoryItemData(ctx context.Context, cfg *runtimecfg.ProcessStreamConfig, env environment.ServiceEnvironment, _ *GetInventoryItemDataDependencies) (*GetInventoryItemData, error) {" / `inventoryservice/internal/app/makers.generated.go:70` "return inventoryItem.MakeGetInventoryItemData(ctx, cfg, env, nil)" — `subject:4fcc6da9fd38 rule:dbc8eaff63e2`
