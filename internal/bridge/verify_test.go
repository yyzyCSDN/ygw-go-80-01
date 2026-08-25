package bridge

import (
	"testing"

	"bridgecontrol/internal/match"
)

func TestDockSeqRedispatchedOnRemeasure(t *testing.T) {
	svc := NewService(Options{})
	matcher := match.NewService(svc)
	svc.SetPlans(matcher)
	svc.Register("B1", "A320")
	if _, err := matcher.Measure("B1", "A320"); err != nil {
		t.Fatalf("measure: %v", err)
	}
	if err := svc.SyncPlan("B1"); err != nil {
		t.Fatalf("sync plan: %v", err)
	}
	if _, err := matcher.Remeasure("B1", "A330"); err != nil {
		t.Fatalf("remeasure: %v", err)
	}
	if err := svc.SyncPlan("B1"); err != nil {
		t.Fatalf("sync plan: %v", err)
	}
	plan, ok := svc.Plan("B1")
	if !ok {
		t.Fatal("plan missing")
	}
	target, found := plan.LiftTarget()
	if !found || target != 520 {
		t.Fatalf("dock sequence not redispatched: target=%d found=%v", target, found)
	}
}
