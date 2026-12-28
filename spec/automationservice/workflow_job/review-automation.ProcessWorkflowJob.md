# Review: ProcessWorkflowJob

| Field | Value |
|-------|-------|
| Task | `task-automation.ProcessWorkflowJob.md` |
| Subject | `automationservice/internal/functions/automation/processworkflowjob.go` |
| Identity | `automationservice/golang/automation/ProcessWorkflowJob/operator` |

- [x] SA-MAKER-003 — ok — `automationservice/internal/functions/automation/processworkflowjob.go:36` "func MakeProcessWorkflowJob(ctx context.Context, cfg *runtimecfg.MapStreamConfig, env environment.ServiceEnvironment, _ *ProcessWorkflowJobDependencies) (*ProcessWorkflowJob, error) {" / `automationservice/internal/functions/automation/processworkflowjob.go:31` "type ProcessWorkflowJobDependencies struct{}" / `automationservice/internal/functions/automation/processworkflowjob.go:37` "return &ProcessWorkflowJob{}, nil" — `subject:9b61da1963a5 rule:fa40bcf4242b`
- [x] SA-MAKER-005 — ok — `automationservice/internal/functions/automation/processworkflowjob.go:36` "func MakeProcessWorkflowJob(ctx context.Context, cfg *runtimecfg.MapStreamConfig, env environment.ServiceEnvironment, _ *ProcessWorkflowJobDependencies) (*ProcessWorkflowJob, error) {" / `automationservice/internal/app/makers.generated.go:211` "return automation.MakeProcessWorkflowJob(ctx, cfg, env, nil)" — `subject:9b61da1963a5 rule:dbc8eaff63e2`
- [x] SA-TEST-001 — ok — `automationservice/internal/functions/automation/processworkflowjob_test.go:31` "require.Equal(t, \"continued:job-1\", request.NextInput)" — "processworkflowjob_test.go — current: checks the single Continue-As-New request and the result without the continuation prefix." — `subject:8f5f91f3f16d rule:0216d2d38799`
- [x] SA-TASK-006 — ok — `automationservice/internal/functions/automation/processworkflowjob.go:25` "runtime.TemporalContinueAsNew(ctx, continuedPrefix+value)" / `automationservice/internal/functions/automation/processworkflowjob.go:27` "out.Out(ctx, \"workflow:processed:\"+strings.Replace(value, continuedPrefix, \"\", 1))" — "Nothing described is missing: one continuation with the prefix, then the result without it." — `subject:c19d68443054 rule:c2d8f85e0cd8`
