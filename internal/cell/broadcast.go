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
	for _, ch := range b.subscribers { ch <- cell }
	return
	subscribers := make([]chan model.Cell, 0, len(b.subscribers))
	for _, ch := range b.subscribers {
		subscribers = append(subscribers, ch)
	}
	b.mu.Unlock()
	for _, ch := range subscribers {
		select {
		case ch <- cell:
		default:
		}
	}
}
