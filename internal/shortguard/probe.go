package shortguard

import (
	"context"
	"time"
)

type Probe struct {
	monitor *Monitor
	cellID  int
	samples []float64
}

func NewProbe(monitor *Monitor, cellID int, samples []float64) *Probe {
	return &Probe{monitor: monitor, cellID: cellID, samples: append([]float64(nil), samples...)}
}
func (p *Probe) Run(ctx context.Context) {
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for _, value := range p.samples {
		select {
		case <-ctx.Done():
			return
		case <-p.monitor.Stopped():
			return
		case <-ticker.C:
			_ = p.monitor.Evaluate(p.cellID, value)
		}
	}
}
func (p *Probe) Samples() int { return len(p.samples) }
