package campaign

import (
	"context"
	"github.com/wyw14/cry-155/internal/model"
	"sync"
)

type MonitorGroup struct {
	alerts  chan model.Incident
	done    chan struct{}
	workers sync.WaitGroup
	once    sync.Once
}

func NewMonitorGroup(size int) *MonitorGroup {
	g := &MonitorGroup{alerts: make(chan model.Incident, size), done: make(chan struct{})}
	return g
}
func (g *MonitorGroup) Alerts() <-chan model.Incident { return g.alerts }
func (g *MonitorGroup) Publish(ctx context.Context, incident model.Incident) bool {
	select {
	case g.alerts <- incident:
		return true
	case <-g.done:
		return false
	case <-ctx.Done():
		return false
	}
}
func (g *MonitorGroup) Start(ctx context.Context, handle func(model.Incident)) {
	g.workers.Add(1)
	go func() {
		defer g.workers.Done()
		for {
			select {
			case incident, ok := <-g.alerts:
				if !ok {
					return
				}
				handle(incident)
			case <-g.done:
				// Shutdown signalled: drain any incidents already buffered so a
				// short-circuit pulse racing with batch teardown is still handled,
				// then exit. The alerts channel is never closed (the group owns it
				// and is the only sender; closing would race with Publish and
				// panic), so a non-blocking drain is sufficient.
				for {
					select {
					case incident, ok := <-g.alerts:
						if !ok {
							return
						}
						handle(incident)
					default:
						return
					}
				}
			case <-ctx.Done():
				return
			}
		}
	}()
}
func (g *MonitorGroup) Stop() { g.once.Do(func() { close(g.done); g.workers.Wait() }) }
