package runtime

import (
	"github.com/google/uuid"
	"github.com/wyw14/cry-155/internal/api"
	"github.com/wyw14/cry-155/internal/model"
	"github.com/wyw14/cry-155/internal/service"
	"net/http"
)

type Runtime struct {
	config  Config
	engine  *service.Engine
	handler http.Handler
}

func New(config Config) *Runtime {
	campaign := model.Campaign{ID: uuid.New(), Name: "shift-A", State: model.StateCharging, CellCount: 24}
	cells := make([]model.Cell, 0, 4)
	for i := 1; i <= 4; i++ {
		cells = append(cells, model.Cell{ID: i, Name: string(rune('A' + i - 1)), State: model.CellReady})
	}
	engine := service.New(campaign, cells)
	_ = engine.Start()
	return &Runtime{config: config, engine: engine, handler: api.NewRouter(engine)}
}
func (r *Runtime) Handler() http.Handler { return r.handler }
func (r *Runtime) Health() map[string]any {
	return map[string]any{"status": "ok", "address": r.config.Address, "campaign": r.engine.Campaign().State}
}
// Close tears down the engine's background streams in the correct order:
// producers (probe) first, then the monitor's send side, then the guard's
// consumer which drains buffered incidents. Calling this prevents a
// "send on closed channel" panic when a probe reports a short-circuit pulse
// during batch teardown.
func (r *Runtime) Close() { r.engine.Close() }
