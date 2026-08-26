package model

import (
	"fmt"
	"math"
)

func ValidateCampaign(c Campaign) error {
	if c.ID == [16]byte{} {
		return fmt.Errorf("campaign id is required")
	}
	if c.Name == "" {
		return fmt.Errorf("campaign name is required")
	}
	if c.CellCount < 1 || c.CellCount > 240 {
		return fmt.Errorf("cell count out of range")
	}
	return nil
}

func ValidateSample(s Sample) error {
	if s.ID == [16]byte{} || s.CellID <= 0 {
		return fmt.Errorf("sample identity is invalid")
	}
	if math.IsNaN(s.Copper) || math.IsInf(s.Copper, 0) {
		return fmt.Errorf("copper concentration is invalid")
	}
	if s.Copper < 0 || s.Copper > 100 {
		return fmt.Errorf("copper concentration out of range")
	}
	return nil
}

func ValidatePlan(p HarvestPlan) error {
	if p.ID == [16]byte{} || p.CampaignID == [16]byte{} {
		return fmt.Errorf("harvest plan identity is invalid")
	}
	if len(p.Cathodes) == 0 || p.Weight <= 0 {
		return fmt.Errorf("harvest plan has no load")
	}
	return nil
}
