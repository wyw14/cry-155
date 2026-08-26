package rectifier

import (
	"github.com/wyw14/cry-155/internal/model"
	"sync"
)

type TripState struct {
	mu      sync.Mutex
	tripped map[int]model.Incident
}

func NewTripState() *TripState { return &TripState{tripped: make(map[int]model.Incident)} }
func (t *TripState) Trip(incident model.Incident) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.tripped[incident.CellID] = incident
}
func (t *TripState) IsTripped(id int) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	_, ok := t.tripped[id]
	return ok
}
func (t *TripState) Clear(id int) { t.mu.Lock(); defer t.mu.Unlock(); delete(t.tripped, id) }
