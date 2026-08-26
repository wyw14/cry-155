package electrolyte

import (
	"fmt"
	"github.com/wyw14/cry-155/internal/model"
	"sync"
)

type Router struct {
	mu     sync.Mutex
	active map[int]string
}

func NewRouter() *Router { return &Router{active: make(map[int]string)} }
func (r *Router) Switch(cellID int, route string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if route == "" {
		return fmt.Errorf("route is required")
	}
	r.active[cellID] = route
	return nil
}
func (r *Router) Route(cellID int) string { r.mu.Lock(); defer r.mu.Unlock(); return r.active[cellID] }
func (r *Router) Snapshot() map[int]string {
	r.mu.Lock()
	defer r.mu.Unlock()
	result := make(map[int]string, len(r.active))
	for id, route := range r.active {
		result[id] = route
	}
	return result
}
func RouteEvent(cellID int, route string) model.Event {
	return model.Event{Kind: "route_changed", Payload: []byte(fmt.Sprintf("%d:%s", cellID, route))}
}
