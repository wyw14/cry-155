package harvest

import (
	"fmt"
	"github.com/google/uuid"
	"github.com/wyw14/cry-155/internal/model"
)

type Planner struct{ active model.HarvestPlan }

func NewPlanner(campaign uuid.UUID) *Planner {
	return &Planner{active: model.HarvestPlan{ID: uuid.New(), CampaignID: campaign, Cathodes: make([]string, 0, 8)}}
}
func (p *Planner) AddCathode(name string) error {
	if name == "" {
		return fmt.Errorf("cathode name is required")
	}
	if p.active.Frozen {
		return fmt.Errorf("plan is frozen")
	}
	p.active.Cathodes = append(p.active.Cathodes, name)
	p.active.Weight += 1.25
	return nil
}
func (p *Planner) Preview(extra string) model.HarvestPlan {
	clone := p.active
	// Copy the cathode slice onto a fresh backing array so the preview can never
	// reverse-write into the active plan. Rehearsing the next harvest order on
	// the page (reorders, candidate swaps, extensions) must not mutate the plan
	// the crane later executes; only Freeze commits a plan.
	clone.Cathodes = append([]string(nil), p.active.Cathodes...)
	if extra != "" {
		clone.Cathodes = append(clone.Cathodes, extra)
		clone.Weight += 1.25
	}
	return clone
}
func (p *Planner) Freeze() model.HarvestPlan {
	p.active.Frozen = true
	// Return a plan whose cathode slice is detached from the planner's active
	// slice so a committed plan stays immutable after handoff.
	frozen := p.active
	frozen.Cathodes = append([]string(nil), p.active.Cathodes...)
	return frozen
}
func (p *Planner) Current() model.HarvestPlan {
	current := p.active
	current.Cathodes = append([]string(nil), p.active.Cathodes...)
	return current
}
