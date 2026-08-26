package cell

import (
	"github.com/wyw14/cry-155/internal/model"
	"sync"
)

type Broadcaster struct {
	mu          sync.Mutex
	subscribers map[int]chan model.Cell
}

func NewBroadcaster() *Broadcaster { return &Broadcaster{subscribers: make(map[int]chan model.Cell)} }
func (b *Broadcaster) Subscribe(id int, buffer int) <-chan model.Cell {
	b.mu.Lock()
	defer b.mu.Unlock()
	ch := make(chan model.Cell, buffer)
	b.subscribers[id] = ch
	return ch
}
func (b *Broadcaster) Unsubscribe(id int) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if ch, ok := b.subscribers[id]; ok {
		delete(b.subscribers, id)
		close(ch)
	}
}
func (b *Broadcaster) Broadcast(cell model.Cell) {
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, ch := range b.subscribers {
		select {
		case ch <- cell:
		default:
			// Slow subscriber: drop this update so a stalled reader can never
			// block the protection chain. Sends stay non-blocking and under the
			// lock so they serialize with Unsubscribe's close and never panic.
		}
	}
}
