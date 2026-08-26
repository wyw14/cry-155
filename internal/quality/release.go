package quality

import (
	"fmt"
	"github.com/wyw14/cry-155/internal/model"
)

type Release struct {
	SampleWindow  *Window
	CurrentWindow *CurrentWindow
}

func NewRelease(samples *Window, currents *CurrentWindow) *Release {
	return &Release{SampleWindow: samples, CurrentWindow: currents}
}
func (r *Release) Approve(plan model.HarvestPlan) error {
	if err := model.ValidatePlan(plan); err != nil {
		return err
	}
	if !r.SampleWindow.Passes() {
		return fmt.Errorf("assay evidence below threshold")
	}
	if err := r.CurrentWindow.Valid(); err != nil {
		return err
	}
	return nil
}
func (r *Release) Summary() map[string]any {
	return map[string]any{"samples_ready": r.SampleWindow.Ready(), "current_points": r.CurrentWindow.Len()}
}
