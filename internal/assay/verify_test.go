package assay

import (
    "os"
    "testing"
)

func TestTransientCalibrationFailureCanRecover(t *testing.T) {
    path := t.TempDir() + "\\calibration.json"
    loader := NewLoader(path)
    if _, err := loader.Load(); err == nil { t.Fatal("expected initial open failure") }
    if err := os.WriteFile(path, []byte(`{"copper_offset":1.5,"acid_factor":1}`), 0o600); err != nil { t.Fatal(err) }
    value, err := loader.Load(); if err != nil { t.Fatal(err) }; if value.CopperOffset != 1.5 { t.Fatalf("value=%+v", value) }
}
