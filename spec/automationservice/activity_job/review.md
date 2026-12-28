# Review: review

- [x] SA-GRAPH-002 — `automationService/activityJob` — ok — `graph/example.generated.yaml:1068` "activityJob:" / `graph/example.generated.yaml:1079` "type: Delay" / `graph/example.generated.yaml:1078` "source: consumeActivityJob" — `subject:b41624f49e71 rule:2e78dd3a737a`
- [x] SA-EFFECT-001 — `automationService/activityJob/consumeActivityJob` — ok — `graph/example.generated.yaml:236` "temporalExecutionType: Activity" / `automationservice/internal/functions/activity/activityjobendpointsource.go:27` "sc.Collect(ctx, value)" — `subject:705ddc82b751 rule:5eaf0123540c`
- [x] SA-MODEL-005 — `automationService/activityJob/consumeActivityJob` — ok — `graph/example.generated.yaml:236` "temporalExecutionType: Activity" / `graph/example.generated.yaml:228` "maximumAttempts: 3" / `graph/example.generated.yaml:235` "taskQueue: automation-activity-jobs" / `graph/example.generated.yaml:219` "activityStartToCloseTimeout: 30000" — `subject:5321b4db4c87 rule:58d502fc37f2`
