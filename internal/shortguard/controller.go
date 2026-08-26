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
		// Normal phase: handle incidents until the context is cancelled. We do
		// not exit on ctx.Done() alone — a probe may still be mid-Evaluate and
		// push a short-circuit pulse after cancellation. Falling through to the
		// drain phase keeps the consumer alive until the monitor's send side is
		// stopped, so such a pulse is still tripped instead of leaving the
		// rectifier at its last setpoint.
		cancelled := false
		for !cancelled {
			select {
			case incident, ok := <-c.monitor.Trips():
				if !ok {
					return
				}
				c.handle(incident)
			case <-ctx.Done():
				cancelled = true
			}
		}
		// Drain phase: keep consuming until the monitor signals that no further
		// sends will occur, then drain whatever remains buffered without
		// blocking. The monitor owns the trips channel and is its only sender,
		// so once Stopped() fires a non-blocking sweep is complete and safe.
		for {
			select {
			case incident, ok := <-c.monitor.Trips():
				if !ok {
					return
				}
				c.handle(incident)
			case <-c.monitor.Stopped():
				for {
					select {
					case incident, ok := <-c.monitor.Trips():
						if !ok {
							return
						}
						c.handle(incident)
					default:
						return
					}
				}
			}
		}
	}()
}
func (c *Controller) handle(incident model.Incident) {
	c.trips.Trip(incident)
	_, _ = c.interlock.Trip(incident.CellID, incident.Message)
}
// Stop stops the monitor's send side (so probes stop producing incidents) and
// then waits for the consumer goroutine to drain buffered incidents and exit.
// The trips channel is intentionally never closed: closing it would race with
// a late send and panic with "send on closed channel".
func (c *Controller) Stop() { c.monitor.Stop(); c.wg.Wait() }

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
// Stop signals shutdown. It closes the done channel — never the alerts
// channel. Closing alerts would race with Publish's send and panic with
// "send on closed channel" when a late probe pulse arrives during shutdown.
func (s *AlertStream) Stop() { s.once.Do(func() { close(s.done) }) }
func (s *AlertStream) Alerts() <-chan model.Incident { return s.alerts }
func (s *AlertStream) Stopped() <-chan struct{}      { return s.done }
