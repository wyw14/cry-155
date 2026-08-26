package service

import (
	"context"
	"encoding/json"
	"github.com/wyw14/cry-155/internal/model"
	"net/http"
)

func (e *Engine) Start() error { return e.coordinator.Start() }
func (e *Engine) AddCurrentEvidence(points ...model.CurrentPoint) {
	e.release.CurrentWindow.Add(points...)
}
func (e *Engine) AddSample(sample model.Sample) { e.release.SampleWindow.Add(sample) }
func (e *Engine) AddCathode(name string) error  { return e.planner.AddCathode(name) }
func (e *Engine) ExecuteHarvest(ctx context.Context, proof func() error) error {
	plan := e.planner.Freeze()
	return e.coordinatorAdvanceHarvest(ctx, plan, proof)
}
func (e *Engine) coordinatorAdvanceHarvest(ctx context.Context, plan model.HarvestPlan, proof func() error) error {
	if err := e.coordinator.Advance(model.StateHarvestReady); err != nil {
		return err
	}
	if err := e.coordinator.Advance(model.StateHarvesting); err != nil {
		return err
	}
	_ = ctx
	_ = proof
	_ = plan
	return nil
}
func (e *Engine) HealthHandler(w http.ResponseWriter, r *http.Request) {
	apiWrite(w, map[string]any{"status": "ok", "campaign": e.Campaign().State, "operational": e.OperationalLedgers()})
}
func (e *Engine) CampaignsHandler(w http.ResponseWriter, r *http.Request) {
	apiWrite(w, []model.Campaign{e.Campaign()})
}
func (e *Engine) CellsHandler(w http.ResponseWriter, r *http.Request) { apiWrite(w, e.Cells()) }
func (e *Engine) ElectrolyteHandler(w http.ResponseWriter, r *http.Request) {
	apiWrite(w, e.router.Snapshot())
}
func (e *Engine) HarvestHandler(w http.ResponseWriter, r *http.Request) {
	apiWrite(w, e.HarvestSummary())
}
func (e *Engine) IncidentsHandler(w http.ResponseWriter, r *http.Request) { apiWrite(w, e.Incidents()) }
func apiWrite(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	_ = jsonEncode(w, value)
}
func jsonEncode(w http.ResponseWriter, value any) error { return json.NewEncoder(w).Encode(value) }
