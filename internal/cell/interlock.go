package cell

import (
	"fmt"
	"github.com/wyw14/cry-155/internal/model"
)

type Interlock struct{ bank *Bank }

func NewInterlock(bank *Bank) *Interlock { return &Interlock{bank: bank} }
func (i *Interlock) Trip(id int, reason string) (model.Incident, error) {
	cell, ok := i.bank.Get(id)
	if !ok {
		return model.Incident{}, model.ErrCapacityUnavailable
	}
	i.bank.Latch(id)
	return model.Incident{CellID: id, Severity: "critical", Message: fmt.Sprintf("%s: %s", cell.Name, reason)}, nil
}
func (i *Interlock) Reset(id int) error {
	cell, ok := i.bank.Get(id)
	if !ok {
		return model.ErrCapacityUnavailable
	}
	if cell.Latched {
		return fmt.Errorf("cell %d remains latched", id)
	}
	return nil
}
