package model

import "fmt"

func (c Campaign) CanMove(next CampaignState) bool {
	switch c.State {
	case StateCharging:
		return next == StateElectrolyzing
	case StateElectrolyzing:
		return next == StateHarvestReady
	case StateHarvestReady:
		return next == StateHarvesting
	case StateHarvesting:
		return next == StateReleased
	default:
		return false
	}
}

func (c *Campaign) Move(next CampaignState) error {
	if !c.CanMove(next) {
		return fmt.Errorf("%w: %s to %s", ErrInvalidTransition, c.State, next)
	}
	c.State = next
	c.Revision++
	return nil
}

func (c Cell) IsOperational() bool { return c.State == CellReady || c.State == CellActive }
func (c Cell) Description() string {
	return fmt.Sprintf("%s:%s epoch=%d current=%.1f", c.Name, c.State, c.Epoch, c.Current)
}
