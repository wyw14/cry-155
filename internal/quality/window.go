package quality

import (
	"github.com/wyw14/cry-155/internal/model"
	"sync"
)

type Window struct {
	mu        sync.Mutex
	samples   []model.Sample
	threshold float64
}

func NewWindow(threshold float64) *Window {
	return &Window{threshold: threshold, samples: make([]model.Sample, 0, 16)}
}
func (w *Window) Add(sample model.Sample) {
	w.mu.Lock()
	defer w.mu.Unlock()
	sample.Raw = append([]byte(nil), sample.Raw...)
	w.samples = append(w.samples, sample)
}
func (w *Window) Ready() bool { w.mu.Lock(); defer w.mu.Unlock(); return len(w.samples) >= 2 }
func (w *Window) Passes() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	if len(w.samples) == 0 {
		return false
	}
	total := 0.0
	for _, sample := range w.samples {
		total += sample.Copper
	}
	return total/float64(len(w.samples)) >= w.threshold
}
func (w *Window) Samples() []model.Sample {
	w.mu.Lock()
	defer w.mu.Unlock()
	result := make([]model.Sample, len(w.samples))
	copy(result, w.samples)
	return result
}
