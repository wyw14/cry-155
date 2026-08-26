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
	release     *quality.Release
	planner     *harvest.Planner
	incidents   []model.Incident
	cancel      context.CancelFunc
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
	engine := &Engine{coordinator: coordinator, bank: bank, router: electrolyte.NewRouter(), monitor: monitor, release: release, planner: planner, incidents: make([]model.Incident, 0), cancel: cancel}
	_ = dispatcher
	return engine
}
func (e *Engine) Close() {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.cancel != nil {
		e.cancel()
		e.cancel = nil
	}
}
func (e *Engine) Campaign() model.Campaign { return e.coordinator.Campaign() }
func (e *Engine) Cells() []model.Cell      { return e.bank.All() }
func (e *Engine) Incidents() []model.Incident {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return append([]model.Incident(nil), e.incidents...)
}
