package assay

import (
    "strings"
    "testing"
)

func TestAssayConsumersRetainIndependentRecords(t *testing.T) {
    decoder := NewDecoder(strings.NewReader("1,99.2,50\n2,88.1,40\n"), nil)
    first, err := decoder.Decode(); if err != nil { t.Fatal(err) }
    second, err := decoder.Decode(); if err != nil { t.Fatal(err) }
    if first.Copper != 99.2 || string(first.Raw) != "99.2" { t.Fatalf("first sample changed after second decode: %+v", first) }
    if second.Copper != 88.1 { t.Fatalf("second sample mismatch: %+v", second) }
}
