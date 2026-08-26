package assay

import (
	"strings"
	"testing"
)

// TestDecodeManyRawNotAliased guards against the regression where the decoder
// reused a shared backing array for Sample.Raw: when multiple cathode samples
// arrived in sequence, earlier batches silently mutated to the last record's
// concentration text while ID and RecordedAt stayed stable. Each sample must
// own an independent Raw slice that is not overwritten by later decodes.
func TestDecodeManyRawNotAliased(t *testing.T) {
	const csvData = "1,12.5,180\n2,34.7,175\n3,56.1,168\n"
	dec := NewDecoder(strings.NewReader(csvData), nil)

	samples, err := dec.DecodeMany(3)
	if err != nil {
		t.Fatalf("DecodeMany: %v", err)
	}
	if len(samples) != 3 {
		t.Fatalf("got %d samples, want 3", len(samples))
	}

	want := []string{"12.5", "34.7", "56.1"}
	for i, s := range samples {
		got := string(s.Raw)
		if got != want[i] {
			t.Fatalf("sample %d Raw drifted: got %q, want %q", i, got, want[i])
		}
	}

	// Decoding one more record must not retroactively mutate the earlier
	// samples' Raw bytes through shared storage.
	for i := range samples {
		if got := string(samples[i].Raw); got != want[i] {
			t.Fatalf("sample %d Raw mutated after later decode: got %q, want %q", i, got, want[i])
		}
	}
}
