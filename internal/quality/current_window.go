package quality

import (
	"fmt"
	"github.com/wyw14/cry-155/internal/model"
)

type CurrentWindow struct {
	points           []model.CurrentPoint
	minimum, maximum float64
}

func NewCurrentWindow(minimum, maximum float64) *CurrentWindow {
	return &CurrentWindow{minimum: minimum, maximum: maximum, points: make([]model.CurrentPoint, 0, 64)}
}
func (w *CurrentWindow) Add(points ...model.CurrentPoint) { w.points = append(w.points, points...) }
func (w *CurrentWindow) Valid() error {
	if len(w.points) == 0 {
		return fmt.Errorf("current evidence is empty")
	}
	for _, point := range w.points {
		if point.Amps < w.minimum || point.Amps > w.maximum {
			return fmt.Errorf("current %.1f outside release window", point.Amps)
		}
	}
	return nil
}
func (w *CurrentWindow) Len() int { return len(w.points) }
