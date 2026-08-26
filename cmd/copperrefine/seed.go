package main

import (
	"github.com/google/uuid"
	"github.com/wyw14/cry-155/internal/model"
	"time"
)

func initialCampaign() model.Campaign {
	return model.Campaign{ID: uuid.New(), Name: "shift-A", State: model.StateCharging, CellCount: 24, StartedAt: time.Now().UTC()}
}

func initialCells() []model.Cell {
	cells := make([]model.Cell, 0, 4)
	for i := 1; i <= 4; i++ {
		cells = append(cells, model.Cell{ID: i, Name: "cell-" + string(rune('A'+i-1)), State: model.CellReady, Current: 0})
	}
	return cells
}
