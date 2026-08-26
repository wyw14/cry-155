package harvest

import (
	"context"
	"github.com/wyw14/cry-155/internal/crane"
	"github.com/wyw14/cry-155/internal/model"
)

type Coordinator struct{ dispatcher *crane.Dispatcher }

func NewCoordinator(dispatcher *crane.Dispatcher) *Coordinator {
	return &Coordinator{dispatcher: dispatcher}
}
func (c *Coordinator) Execute(ctx context.Context, plan model.HarvestPlan, proof func() error) error {
	return c.dispatcher.Dispatch(ctx, plan, proof)
}
func (c *Coordinator) Capacity() float64 { return c.dispatcher.Capacity() }
