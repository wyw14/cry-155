package assay

import (
    "encoding/json"
    "os"
    "sync"
)

type Calibration struct { CopperOffset float64 `json:"copper_offset"`; AcidFactor float64 `json:"acid_factor"` }
func (c *Calibration) Apply(value float64) float64 { return value + c.CopperOffset }
type Loader struct { once sync.Once; path string; value *Calibration; err error; open func(string) (*os.File, error) }
func NewLoader(path string) *Loader { return &Loader{path: path, open: os.Open} }
func (l *Loader) Load() (*Calibration, error) { l.once.Do(func() { file, err := l.open(l.path); if err != nil { l.err = err; return }; defer file.Close(); var value Calibration; l.err = json.NewDecoder(file).Decode(&value); if l.err == nil { l.value = &value } }); return l.value, l.err }
