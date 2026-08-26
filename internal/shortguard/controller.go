package shortguard

import (
	"context"
	"github.com/wyw14/cry-155/internal/cell"
	"github.com/wyw14/cry-155/internal/model"
	"github.com/wyw14/cry-155/internal/rectifier"
	"sync"
)

type Controller struct {
	monitor   *Monitor
	interlock *cell.Interlock
	trips     *rectifier.TripState
	wg        sync.WaitGroup
}

func NewController(m *Monitor, i *cell.Interlock, t *rectifier.TripState) *Controller {
	return &Controller{monitor: m, interlock: i, trips: t}
}
func (c *Controller) Start(ctx context.Context) {
	c.wg.Add(1)
	go func() {
		defer c.wg.Done()
		for {
			select {
			case incident, ok := <-c.monitor.Trips():
				if !ok {
					return
				}
				c.handle(incident)
			case <-ctx.Done():
				return
			}
		}
	}()
}
func (c *Controller) handle(incident model.Incident) {
	c.trips.Trip(incident)
	_, _ = c.interlock.Trip(incident.CellID, incident.Message)
}
func (c *Controller) Stop() { c.wg.Wait() }

type AlertStream struct {
	alerts chan model.Incident
	done   chan struct{}
	once   sync.Once
}

func NewAlertStream() *AlertStream {
	return &AlertStream{alerts: make(chan model.Incident), done: make(chan struct{})}
}
func (s *AlertStream) Publish(ctx context.Context, incident model.Incident) bool {
	select {
	case s.alerts <- incident:
		return true
	case <-s.done:
		return false
	case <-ctx.Done():
		return false
	}
}
func (s *AlertStream) Stop() { s.once.Do(func() { close(s.alerts) }) }
