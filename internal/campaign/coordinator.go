package campaign

import (
	"fmt"
	"github.com/google/uuid"
	"github.com/wyw14/cry-155/internal/cell"
	"github.com/wyw14/cry-155/internal/journal"
	"github.com/wyw14/cry-155/internal/model"
	"github.com/wyw14/cry-155/internal/rectifier"
	"sync"
)

type Coordinator struct {
	mu        sync.Mutex
	campaign  model.Campaign
	bank      *cell.Bank
	rectifier *rectifier.Controller
	journal   *journal.Store
}

func NewCoordinator(c model.Campaign, bank *cell.Bank, r *rectifier.Controller, j *journal.Store) *Coordinator {
	return &Coordinator{campaign: c, bank: bank, rectifier: r, journal: j}
}
func (c *Coordinator) Start() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := model.ValidateCampaign(c.campaign); err != nil {
		return err
	}
	if err := c.campaign.Move(model.StateElectrolyzing); err != nil {
		return err
	}
	for _, cell := range c.bank.All() {
		if _, err := c.rectifier.Set(cell.ID, 1200); err != nil {
			return err
		}
	}
	event, err := journal.NewEvent("campaign_started", c.campaign.ID, c.campaign)
	if err == nil {
		err = c.journal.Append(event)
	}
	return err
}
func (c *Coordinator) Campaign() model.Campaign { c.mu.Lock(); defer c.mu.Unlock(); return c.campaign }
func (c *Coordinator) Advance(next model.CampaignState) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.campaign.Move(next); err != nil {
		return fmt.Errorf("advance campaign: %w", err)
	}
	event, err := journal.NewEvent("campaign_"+string(next), c.campaign.ID, c.campaign)
	if err == nil {
		err = c.journal.Append(event)
	}
	return err
}
func (c *Coordinator) ID() uuid.UUID { c.mu.Lock(); defer c.mu.Unlock(); return c.campaign.ID }
