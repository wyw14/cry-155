package crane

import (
	"context"
	"fmt"
	"github.com/google/uuid"
)

type Reservation struct {
	ID       uuid.UUID
	Weight   float64
	pool     *Pool
	released bool
}

func Reserve(ctx context.Context, pool *Pool, weight float64) (*Reservation, error) {
	if weight <= 0 {
		return nil, fmt.Errorf("weight must be positive")
	}
	if err := pool.Acquire(ctx, weight); err != nil {
		return nil, err
	}
	return &Reservation{ID: uuid.New(), Weight: weight, pool: pool}, nil
}
func (r *Reservation) Release() {
	if r == nil || r.released {
		return
	}
	r.pool.Release(r.Weight)
	r.released = true
}
func (r *Reservation) Confirm() error {
	if r == nil || r.released {
		return fmt.Errorf("reservation is closed")
	}
	return nil
}
