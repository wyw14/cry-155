package service

import "github.com/wyw14/cry-155/internal/model"

type Snapshot struct {
	Campaign  model.Campaign   `json:"campaign"`
	Cells     []model.Cell     `json:"cells"`
	Incidents []model.Incident `json:"incidents"`
}

func (e *Engine) Snapshot() Snapshot {
	return Snapshot{Campaign: e.Campaign(), Cells: e.Cells(), Incidents: e.Incidents()}
}
func (e *Engine) QualitySummary() map[string]any { return e.release.Summary() }
func (e *Engine) HarvestSummary() map[string]any {
	plan := e.planner.Current()
	return map[string]any{"plan_id": plan.ID.String(), "cathodes": len(plan.Cathodes), "weight": plan.Weight, "capacity": 12 - plan.Weight}
}
