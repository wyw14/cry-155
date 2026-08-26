package shortguard

import "testing"

func TestHealthyCellHasNoTypedNilFault(t *testing.T) { if err := FaultFor(4, 900); err != nil { t.Fatalf("unexpected fault: %v", err) } }
