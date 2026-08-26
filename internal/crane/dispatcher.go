package crane

import (
	"context"
	"fmt"
	"github.com/wyw14/cry-155/internal/model"
)

type Dispatcher struct{ pool *Pool }

func NewDispatcher(pool *Pool) *Dispatcher { return &Dispatcher{pool: pool} }
func (d *Dispatcher) Dispatch(ctx context.Context, plan model.HarvestPlan, proof func() error) error {
	reservation, err := Reserve(ctx, d.pool, plan.Weight)
	if err != nil {
		return err
	}
	defer reservation.Release()
	if err := proof(); err != nil {
		return fmt.Errorf("weight proof: %w", err)
	}
	if err := reservation.Confirm(); err != nil {
		return err
	}
	return nil
}
func (d *Dispatcher) Capacity() float64 { return d.pool.Available() }
