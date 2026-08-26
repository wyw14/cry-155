package cell

import (
	"github.com/wyw14/cry-155/internal/model"
	"sync"
)

type Bank struct {
	mu    sync.RWMutex
	cells map[int]model.Cell
}

func NewBank(cells []model.Cell) *Bank {
	byID := make(map[int]model.Cell, len(cells))
	for _, cell := range cells {
		byID[cell.ID] = cell
	}
	return &Bank{cells: byID}
}
func (b *Bank) Get(id int) (model.Cell, bool) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	cell, ok := b.cells[id]
	return cell, ok
}
func (b *Bank) SetCurrent(id int, amps float64, epoch uint64) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	cell, ok := b.cells[id]
	if !ok {
		return model.ErrCapacityUnavailable
	}
	cell.Current, cell.Epoch, cell.State = amps, epoch, model.CellActive
	b.cells[id] = cell
	return nil
}
func (b *Bank) Latch(id int) {
	b.mu.Lock()
	defer b.mu.Unlock()
	cell, ok := b.cells[id]
	if ok {
		cell.Latched = true
		cell.State = model.CellLatched
		b.cells[id] = cell
	}
}
func (b *Bank) All() []model.Cell {
	b.mu.RLock()
	defer b.mu.RUnlock()
	result := make([]model.Cell, 0, len(b.cells))
	for _, cell := range b.cells {
		result = append(result, cell)
	}
	return result
}
