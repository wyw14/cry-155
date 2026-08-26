package crane

import (
	"context"
	"fmt"
	"github.com/wyw14/cry-155/internal/model"
)

type Dispatcher struct{ pool *Pool }

func NewDispatcher(pool *Pool) *Dispatcher { return &Dispatcher{pool: pool} }
func (d *Dispatcher) Dispatch(ctx context.Context, plan model.HarvestPlan, proof func() error) (err error) {
	reservation, err := Reserve(ctx, d.pool, plan.Weight)
	if err != nil {
		return err
	}
	// The crane slot is held from the moment we reserve it. If any subsequent
	// step (the cathode weight proof or confirmation) fails, the slot must be
	// returned to the pool, otherwise each failed weight check permanently
	// occupies a crane admission even though no lift ever runs — the crane
	// sits idle while "admission used" stays full and new batches stall on
	// "waiting for crane".
	defer func() {
		if err != nil {
			reservation.Release()
		}
	}()
	if err = proof(); err != nil {
		return fmt.Errorf("weight proof: %w", err)
	}
	if err = reservation.Confirm(); err != nil {
		return err
	}
	return nil
}
func (d *Dispatcher) Capacity() float64 { return d.pool.Available() }
