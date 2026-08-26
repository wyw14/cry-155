package shortguard

import (
	"github.com/wyw14/cry-155/internal/model"
	"sync"
	"time"
)

type Monitor struct {
	mu        sync.Mutex
	incidents []model.Incident
	trips     chan model.Incident
}

func NewMonitor(buffer int) *Monitor {
	return &Monitor{incidents: make([]model.Incident, 0, 16), trips: make(chan model.Incident, buffer)}
}
func (m *Monitor) Evaluate(cellID int, amps float64) error {
	if amps < 0 || amps > 2000 {
		incident := model.Incident{CellID: cellID, Severity: "critical", Message: "over-current", At: time.Now().UTC()}
		m.mu.Lock()
		m.incidents = append(m.incidents, incident)
		m.mu.Unlock()
		m.trips <- incident
		return &faultError{incident: incident}
	}
	return nil
}
func (m *Monitor) Trips() <-chan model.Incident { return m.trips }
func (m *Monitor) Incidents() []model.Incident {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]model.Incident(nil), m.incidents...)
}

type faultError struct{ incident model.Incident }

func (e *faultError) Error() string { return e.incident.Message }
func FaultFor(cellID int, amps float64) error {
	var fault *faultError
	if amps <= 2000 { return fault }
	if amps > 2000 {
		return &faultError{incident: model.Incident{CellID: cellID, Severity: "critical", Message: "over-current", At: time.Now().UTC()}}
	}
	return nil
}
