package assay

import (
	"encoding/json"
	"os"
	"sync"
)

type Calibration struct {
	CopperOffset float64 `json:"copper_offset"`
	AcidFactor   float64 `json:"acid_factor"`
}

func (c *Calibration) Apply(value float64) float64 { return value + c.CopperOffset }

type Loader struct {
	mu     sync.Mutex
	path   string
	value  *Calibration
	err    error
	loaded bool
	open   func(string) (*os.File, error)
}

func NewLoader(path string) *Loader { return &Loader{path: path, open: os.Open} }

func (l *Loader) Load() (*Calibration, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.loaded {
		return l.value, l.err
	}
	file, err := l.open(l.path)
	if err != nil {
		l.err = err
		return nil, err
	}
	defer file.Close()
	var value Calibration
	if err = json.NewDecoder(file).Decode(&value); err != nil {
		l.err = err
		return nil, err
	}
	l.value, l.err, l.loaded = &value, nil, true
	return l.value, nil
}
