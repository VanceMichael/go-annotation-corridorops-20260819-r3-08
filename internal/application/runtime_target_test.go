package application

import (
	"context"
	"testing"
	"time"

	"corridorops/internal/fault"
	"corridorops/internal/policy"
)

func TestCanceledDecisionHasNoSideEffects(t *testing.T) {
	coordinator, _, _, now := newRuntimeCoordinator(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	request := DecisionRequest{Rule: "InspectionWindowIsSafe", Actor: "planner", RequestID: "request-canceled-decision", Context: policy.Context{TenantID: "tenant-a", StartsAt: now.Add(time.Hour), EndsAt: now.Add(2 * time.Hour), Confidence: 90, GasPPM: 10, WaterLevelCM: 100}}
	_, err := coordinator.Evaluate(ctx, request)
	if !fault.IsCode(err, fault.CodeCanceled) {
		t.Fatalf("expected canceled, got %v", err)
	}
	overview, _ := coordinator.Overview(context.Background(), "tenant-a")
	if overview["audit_events"] != 0 || overview["outbox_jobs"] != 0 {
		t.Fatalf("canceled decision persisted: %+v", overview)
	}
}
