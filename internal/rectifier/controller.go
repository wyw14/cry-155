package rectifier

import (
	"github.com/wyw14/cry-155/internal/cell"
	"sync"
)

type Controller struct {
	mu     sync.Mutex
	bank   *cell.Bank
	epoch  uint64
	output map[int]float64
}

func NewController(bank *cell.Bank) *Controller {
	return &Controller{bank: bank, output: make(map[int]float64)}
}
func (c *Controller) Set(id int, amps float64) (uint64, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.epoch++
	if err := c.bank.SetCurrent(id, amps, c.epoch); err != nil {
		return 0, err
	}
	c.output[id] = amps
	return c.epoch, nil
}
func (c *Controller) Output(id int) float64 { c.mu.Lock(); defer c.mu.Unlock(); return c.output[id] }
func (c *Controller) Epoch() uint64         { c.mu.Lock(); defer c.mu.Unlock(); return c.epoch }
