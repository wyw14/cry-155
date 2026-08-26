package harvest

import (
	"testing"

	"github.com/google/uuid"
)

func testCampaignID() uuid.UUID { return uuid.New() }

// TestPreviewDoesNotMutateActive verifies that rehearsing the next harvest order
// on the page (via Preview) cannot reverse-write candidate cathodes into the
// active plan the crane later executes. This is the regression guard for the bug
// where preview data was aliasing the active plan's cathode slice.
func TestPreviewDoesNotMutateActive(t *testing.T) {
	planner := NewPlanner(testCampaignID())

	if err := planner.AddCathode("cathode-A"); err != nil {
		t.Fatalf("add cathode A: %v", err)
	}
	if err := planner.AddCathode("cathode-B"); err != nil {
		t.Fatalf("add cathode B: %v", err)
	}

	before := planner.Current()
	preview := planner.Preview("cathode-C")

	// Simulate the page rehearsing a reorder/candidate swap on the preview only.
	preview.Cathodes[0] = "cathode-CANDIDATE"
	preview.Cathodes[1] = "cathode-CANDIDATE-2"

	// The active plan must be untouched: no candidate cathodes, original order.
	active := planner.Current()
	if len(active.Cathodes) != len(before.Cathodes) {
		t.Fatalf("active cathode count changed through preview: got %d want %d",
			len(active.Cathodes), len(before.Cathodes))
	}
	for i, want := range []string{"cathode-A", "cathode-B"} {
		if got := active.Cathodes[i]; got != want {
			t.Fatalf("active cathode[%d] rewritten by preview: got %q want %q", i, got, want)
		}
	}

	// Preview itself must carry the extra candidate without polluting active.
	if preview.Cathodes[2] != "cathode-C" {
		t.Fatalf("preview missing extra candidate: got %q", preview.Cathodes[2])
	}
	if activeContains(planner, "cathode-C") {
		t.Fatalf("preview leaked candidate cathode-C into active plan")
	}
}

// TestPreviewBackingArrayIsolated confirms the preview's slice does not share the
// active plan's backing array, even before any candidate is appended.
func TestPreviewBackingArrayIsolated(t *testing.T) {
	planner := NewPlanner(testCampaignID())
	_ = planner.AddCathode("cathode-A")

	preview := planner.Preview("cathode-B")
	if cap(preview.Cathodes) <= len(planner.Current().Cathodes) {
		// If the backing array were shared, appending the extra cathode would
		// have grown in place and the active slice's backing array would now
		// also contain the appended value just past its len.
		t.Fatalf("preview shares backing array with active plan: cap=%d",
			cap(preview.Cathodes))
	}

	// Mutating preview must not touch active even via in-range writes.
	preview.Cathodes[0] = "cathode-X"
	if planner.Current().Cathodes[0] != "cathode-A" {
		t.Fatalf("preview in-range write aliased into active plan: got %q",
			planner.Current().Cathodes[0])
	}
}

// TestFreezeAndCurrentReturnCopies ensures the executed/committed plan and the
// summary snapshot also stay detached from the planner's mutable slice.
func TestFreezeAndCurrentReturnCopies(t *testing.T) {
	planner := NewPlanner(testCampaignID())
	_ = planner.AddCathode("cathode-A")

	current := planner.Current()
	current.Cathodes[0] = "cathode-MUT"
	if planner.Current().Cathodes[0] != "cathode-A" {
		t.Fatalf("Current() returned a slice aliasing the planner's active plan")
	}

	frozen := planner.Freeze()
	frozen.Cathodes[0] = "cathode-MUT"
	if planner.Current().Cathodes[0] != "cathode-A" {
		t.Fatalf("Freeze() returned a slice aliasing the planner's active plan")
	}
	if !planner.Current().Frozen {
		t.Fatalf("Freeze() did not freeze the active plan")
	}
}

func activeContains(p *Planner, name string) bool {
	for _, c := range p.Current().Cathodes {
		if c == name {
			return true
		}
	}
	return false
}
