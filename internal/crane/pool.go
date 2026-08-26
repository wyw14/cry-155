package crane

import (
	"context"
	"github.com/wyw14/cry-155/internal/model"
	"sync"
)

type Pool struct {
	mu       sync.Mutex
	cond     *sync.Cond
	capacity float64
	used     float64
}

func NewPool(capacity float64) *Pool {
	p := &Pool{capacity: capacity}
	p.cond = sync.NewCond(&p.mu)
	return p
}
func (p *Pool) Acquire(ctx context.Context, weight float64) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	for p.capacity-p.used < weight {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		p.cond.Wait()
	}
	p.used += weight
	return nil
}
func (p *Pool) Release(weight float64) {
	p.mu.Lock()
	p.used -= weight
	if p.used < 0 {
		p.used = 0
	}
	p.cond.Broadcast()
	p.mu.Unlock()
}
func (p *Pool) Available() float64 { p.mu.Lock(); defer p.mu.Unlock(); return p.capacity - p.used }
func (p *Pool) Reservation(weight float64) model.Event {
	return model.Event{Kind: "crane_reserved", Payload: []byte{}}
}
