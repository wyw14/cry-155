package shortguard

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/wyw14/cry-155/internal/cell"
	"github.com/wyw14/cry-155/internal/model"
	"github.com/wyw14/cry-155/internal/rectifier"
)

// TestShutdownRaceNoPanic reproduces the reported failure: ending a refine
// batch (which stops the monitor) while a probe is reporting a short-circuit
// pulse must not panic with "send on closed channel", and the buffered pulse
// must still trip the rectifier state instead of being dropped.
func TestShutdownRaceNoPanic(t *testing.T) {
	bank := cell.NewBank([]model.Cell{{ID: 7, Name: "cell-G", State: model.CellActive, Current: 1200}})
	monitor := NewMonitor(4)
	tripState := rectifier.NewTripState()
	interlock := cell.NewInterlock(bank)
	guard := NewController(monitor, interlock, tripState)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	guard.Start(ctx)

	// Probe feeds a steady stream of over-current pulses (2500A each).
	samples := make([]float64, 0, 200)
	for i := 0; i < 200; i++ {
		samples = append(samples, 2500)
	}
	probe := NewProbe(monitor, 7, samples)

	var runWg sync.WaitGroup
	runWg.Add(1)
	go func() {
		defer runWg.Done()
		probe.Run(ctx)
	}()

	// Let the probe run briefly so trips are buffered/consumed.
	time.Sleep(20 * time.Millisecond)

	// Simultaneously "end the batch": cancel the context and stop the guard.
	// The monitor's Stop happens after cancel inside guard.Stop(); a pulse may
	// land in between. This must not panic.
	cancel()
	guard.Stop()
	runWg.Wait()

	// The guard must have tripped at least one incident despite the shutdown
	// race — proving the rectifier did not silently keep its last setpoint.
	if !tripState.IsTripped(7) {
		t.Fatalf("expected cell 7 to be tripped during shutdown, but it was not")
	}
}

// TestMonitorEvaluateAfterStop verifies a late Evaluate (pulse arriving after
// Stop) returns cleanly and never blocks or panics.
func TestMonitorEvaluateAfterStop(t *testing.T) {
	monitor := NewMonitor(1)
	monitor.Stop()
	done := make(chan struct{})
	go func() {
		defer close(done)
		// Over-current after stop: previously a blocking send or a panic on a
		// closed channel. Now it drops on done and returns immediately.
		_ = monitor.Evaluate(3, 3000)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Evaluate did not return after Stop (blocked or panicked)")
	}
}
