# Review: ProcessScheduledWorkflow

| Field | Value |
|-------|-------|
| Task | `task-automation.ProcessScheduledWorkflow.md` |
| Subject | `automationservice/internal/functions/automation/processscheduledworkflow.go` |
| Identity | `automationservice/golang/automation/ProcessScheduledWorkflow/operator` |

- [x] SA-MAKER-003 — ok — `automationservice/internal/functions/automation/processscheduledworkflow.go:30` "func MakeProcessScheduledWorkflow(ctx context.Context, cfg *runtimecfg.MapStreamConfig, env environment.ServiceEnvironment, _ *ProcessScheduledWorkflowDependencies) (*ProcessScheduledWorkflow, error) {" / `automationservice/internal/functions/automation/processscheduledworkflow.go:25` "type ProcessScheduledWorkflowDependencies struct{}" / `automationservice/internal/functions/automation/processscheduledworkflow.go:31` "return &ProcessScheduledWorkflow{}, nil" — `subject:3f978a0b9c9b rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `automationservice/internal/functions/automation/processscheduledworkflow.go:30` "func MakeProcessScheduledWorkflow(ctx context.Context, cfg *runtimecfg.MapStreamConfig, env environment.ServiceEnvironment, _ *ProcessScheduledWorkflowDependencies) (*ProcessScheduledWorkflow, error) {" / `automationservice/internal/app/makers.generated.go:163` "return automation.MakeProcessScheduledWorkflow(ctx, cfg, env, nil)" — `subject:3f978a0b9c9b rule:dbc8eaff63e2`
- [x] SA-TEST-001 — ok — `automationservice/internal/functions/automation/processscheduledworkflow_test.go:21` "collected)" — "processscheduledworkflow_test.go — current: checks the exact Workflow result for a scheduled trigger." — `subject:9c64d1f56bce rule:0216d2d38799`
- [x] SA-TASK-006 — ok — `automationservice/internal/functions/automation/processscheduledworkflow.go:21` "\"workflow:processed:\"+value" — "Nothing described is missing: the job is returned with the described prefix." — `subject:d419571c0890 rule:c2d8f85e0cd8`
