package cell

import (
    "testing"
    "time"
    "github.com/wyw14/cry-155/internal/model"
)

func TestSlowCellSubscriberCannotBlockShortTrip(t *testing.T) {
    broadcaster := NewBroadcaster()
    _ = broadcaster.Subscribe(1, 0)
    done := make(chan struct{})
    go func() { broadcaster.Broadcast(model.Cell{ID: 1}); close(done) }()
    select { case <-done: case <-time.After(150 * time.Millisecond): t.Fatal("broadcast held the protection path") }
}
