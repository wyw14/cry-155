package service

import (
	"context"
	"github.com/wyw14/cry-155/internal/campaign"
	"github.com/wyw14/cry-155/internal/cell"
	"github.com/wyw14/cry-155/internal/crane"
	"github.com/wyw14/cry-155/internal/electrolyte"
	"github.com/wyw14/cry-155/internal/harvest"
	"github.com/wyw14/cry-155/internal/journal"
	"github.com/wyw14/cry-155/internal/model"
	"github.com/wyw14/cry-155/internal/quality"
	"github.com/wyw14/cry-155/internal/rectifier"
	"github.com/wyw14/cry-155/internal/shortguard"
	"sync"
)

type Engine struct {
	mu          sync.RWMutex
	coordinator *campaign.Coordinator
	bank        *cell.Bank
	router      *electrolyte.Router
	monitor     *shortguard.Monitor
	guard       *shortguard.Controller
	release     *quality.Release
	planner     *harvest.Planner
	incidents   []model.Incident
	cancel      context.CancelFunc
	ctx         context.Context
}

func New(campaignValue model.Campaign, cells []model.Cell) *Engine {
	bank := cell.NewBank(cells)
	journalStore := journal.NewStore("")
	rectifierController := rectifier.NewController(bank)
	coordinator := campaign.NewCoordinator(campaignValue, bank, rectifierController, journalStore)
	monitor := shortguard.NewMonitor(16)
	interlock := cell.NewInterlock(bank)
	tripState := rectifier.NewTripState()
	guard := shortguard.NewController(monitor, interlock, tripState)
	ctx, cancel := context.WithCancel(context.Background())
	guard.Start(ctx)
	cranePool := crane.NewPool(12)
	dispatcher := crane.NewDispatcher(cranePool)
	planner := harvest.NewPlanner(campaignValue.ID)
	release := quality.NewRelease(quality.NewWindow(90), quality.NewCurrentWindow(900, 1500))
	engine := &Engine{coordinator: coordinator, bank: bank, router: electrolyte.NewRouter(), monitor: monitor, guard: guard, release: release, planner: planner, incidents: make([]model.Incident, 0), cancel: cancel, ctx: ctx}
	_ = dispatcher
	return engine
}
func (e *Engine) Close() {
	e.mu.Lock()
	if e.cancel != nil {
		// Cancel the context first so the probe stops sampling. Then stop the
		// monitor (its only sender) so no more incidents are produced. Finally
		// wait for the guard to drain any buffered short-circuit pulses and
		// exit — this ensures a pulse that raced in just before batch teardown
		// is still tripped instead of leaving the rectifier at its last
		// setpoint. Closing the trips channel is avoided: the monitor owns it
		// and a late send would panic with "send on closed channel".
		e.cancel()
		e.cancel = nil
	}
	guard := e.guard
	e.mu.Unlock()
	if guard != nil {
		guard.Stop()
	}
}
func (e *Engine) Campaign() model.Campaign { return e.coordinator.Campaign() }
func (e *Engine) Cells() []model.Cell      { return e.bank.All() }
func (e *Engine) Incidents() []model.Incident {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return append([]model.Incident(nil), e.incidents...)
}
