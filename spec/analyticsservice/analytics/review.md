# Review: review

- [x] SA-GRAPH-002 — `analyticsService/analytics` — ok — `graph/example.generated.yaml:590` "analytics:" / `graph/example.generated.yaml:595` "type: Input" / `graph/example.generated.yaml:592` "endpoint: orderProcessed" / `analyticsservice/internal/functions/analytics/countorderprocessed.go:37` "_, duplicate := f.seen[value.EventID]" — `subject:5552d55095b3 rule:2e78dd3a737a`
- [x] SA-EFFECT-001 — `analyticsService/analytics/consumeOrderProcessed` — ok — `graph/example.generated.yaml:592` "endpoint: orderProcessed" / `analyticsservice/internal/functions/analytics/countorderprocessed.go:37` "_, duplicate := f.seen[value.EventID]" — `subject:5f639f87349f rule:5eaf0123540c`
