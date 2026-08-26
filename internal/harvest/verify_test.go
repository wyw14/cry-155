package harvest

import "testing"

func TestHarvestPreviewCannotMutateActivePlan(t *testing.T) {
    planner := NewPlanner([16]byte{1})
    if err := planner.AddCathode("A"); err != nil { t.Fatal(err) }
    preview := planner.Preview("B")
    if len(preview.Cathodes) != 2 { t.Fatalf("preview length=%d", len(preview.Cathodes)) }
    retained := planner.active.Cathodes[:2]
    if retained[1] != "" { t.Fatalf("preview wrote into active plan storage: %+v", retained) }
}
