# Review: review

- [x] SA-LIFECYCLE-001 — `inventoryService` — ok — `graph/example.generated.yaml:1433` "name: Inventory Service" / `inventoryservice/cmd/service/main.go:17` "if err := inventoryservice.Start(" / `inventoryservice/internal/app/service.generated.go:91` "go func() { defer close(runtimeDone); s.ServiceApp.Stop(timeoutCtx) }()" — `subject:4d6fbdcf935d rule:10afe2a8a230`
- [x] SA-ERROR-002 — `inventoryservice/code/cmd/service/main.go` — ok — `inventoryservice/cmd/service/main.go:26` "log.Printf(\"start service error: %s\", err.Error())" — `subject:d7db0e346526 rule:c3948681de40`
- [x] SA-ERROR-002 — `inventoryservice/code/internal/app/service.go` — ok — `inventoryservice/internal/app/service.go:127` "return fmt.Errorf(\"set HTTP server makers: %w\", err)" — `subject:d876e8b8715e rule:c3948681de40`
