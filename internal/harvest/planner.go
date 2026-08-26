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
	clone.Cathodes = append([]string(nil), p.active.Cathodes...)
	if extra != "" {
		clone.Cathodes = append(clone.Cathodes, extra)
		clone.Weight += 1.25
	}
	return clone
}
func (p *Planner) Freeze() model.HarvestPlan  { p.active.Frozen = true; return p.active }
func (p *Planner) Current() model.HarvestPlan { return p.active }
