package harvest

import (
	"fmt"
	"github.com/wyw14/cry-155/internal/model"
	"github.com/wyw14/cry-155/internal/quality"
)

func ReleasePlan(release *quality.Release, plan model.HarvestPlan) error {
	if err := release.Approve(plan); err != nil {
		return fmt.Errorf("quality release: %w", err)
	}
	return nil
}
func Result(plan model.HarvestPlan) map[string]any {
	return map[string]any{"plan_id": plan.ID.String(), "cathodes": len(plan.Cathodes), "weight": plan.Weight}
}
