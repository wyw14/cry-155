package crane

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-155/internal/model"
)

// TestDispatch_ReleasesSlotOnWeightProofFailure reproduces the leak that left
// the crane "idle" while admission was reported full. Before the fix, a failed
// cathode weight check returned from Dispatch without releasing the reserved
// crane slot, so each failed weight check permanently consumed admission. After
// enough failures the pool filled up, new batches stalled on "waiting for
// crane", active lifts stayed zero, yet the crane had nothing to do.
func TestDispatch_ReleasesSlotOnWeightProofFailure(t *testing.T) {
	const capacity = 12.0
	const weight = 1.25
	pool := NewPool(capacity)
	dispatcher := NewDispatcher(pool)

	plan := model.HarvestPlan{ID: uuid.New(), CampaignID: uuid.New(), Cathodes: []string{"C1"}, Weight: weight}
	failProof := func() error { return errors.New("cathode weight mismatch") }

	// Repeated failed weight checks must not accumulate admission.
	// capacity 12 / weight 1.25 = 9.6, so ~10 failures would fill the pool
	// if each leaked a slot. Run well past that to be sure.
	const failedAttempts = 14
	// Use a deadline so a regression surfaces as a hard failure instead of
	// the hang ("waiting for crane") seen in production.
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	for i := 0; i < failedAttempts; i++ {
		err := dispatcher.Dispatch(ctx, plan, failProof)
		if err == nil {
			t.Fatalf("attempt %d: expected proof failure, got nil", i)
		}
	}

	if got := pool.Available(); got != capacity {
		t.Fatalf("after %d failed weight checks, admission leaked: available = %v, want %v (crane should be idle/free)",
			failedAttempts, got, capacity)
	}

	// After the storm of failures, a succeeding batch must acquire the crane
	// without stalling — proving admission was returned to the pool.
	okProof := func() error { return nil }
	if err := dispatcher.Dispatch(ctx, plan, okProof); err != nil {
		t.Fatalf("post-failure dispatch should succeed when admission was released: %v", err)
	}
}

// TestDispatch_KeepsSlotOnSuccess confirms the happy path still consumes a slot
// (so the failure-release path is not over-releasing on success).
func TestDispatch_KeepsSlotOnSuccess(t *testing.T) {
	const capacity = 12.0
	const weight = 1.25
	pool := NewPool(capacity)
	dispatcher := NewDispatcher(pool)
	plan := model.HarvestPlan{ID: uuid.New(), CampaignID: uuid.New(), Cathodes: []string{"C1"}, Weight: weight}

	if err := dispatcher.Dispatch(context.Background(), plan, func() error { return nil }); err != nil {
		t.Fatalf("dispatch failed: %v", err)
	}
	if want, got := capacity-weight, pool.Available(); got != want {
		t.Fatalf("available = %v, want %v (slot should remain held on success)", got, want)
	}
}

// TestAcquire_RespectsContextCancel guards against the unrecoverable
// "waiting for crane" hang: when the pool is full, Acquire must return
// promptly when its context is cancelled rather than blocking forever on
// the cond var. Before the fix, cond.Wait() ignored ctx.Done(), so once
// admission was exhausted every subsequent dispatch stalled permanently.
func TestAcquire_RespectsContextCancel(t *testing.T) {
	pool := NewPool(1.0)
	if err := pool.Acquire(context.Background(), 1.0); err != nil {
		t.Fatalf("prime acquire: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	start := time.Now()
	err := pool.Acquire(ctx, 1.0)
	elapsed := time.Since(start)

	if err == nil {
		t.Fatal("expected Acquire on a full pool to fail, got nil")
	}
	if err != ctx.Err() {
		t.Fatalf("expected ctx error %v, got %v", ctx.Err(), err)
	}
	if elapsed > time.Second {
		t.Fatalf("Acquire ignored cancellation and blocked for %v; should return ~immediately after ctx cancel", elapsed)
	}
}
