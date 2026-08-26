package crane

import (
    "context"
    "testing"
    "time"
)

func TestCraneWaiterRechecksCapacityAfterWake(t *testing.T) {
    pool := NewPool(3); if err := pool.Acquire(context.Background(), 2); err != nil { t.Fatal(err) }
    result := make(chan error, 1); go func() { result <- pool.Acquire(context.Background(), 3) }()
    time.Sleep(20 * time.Millisecond)
    pool.Release(1)
    select { case <-result: t.Fatal("waiter crossed capacity predicate"); case <-time.After(50 * time.Millisecond): }
    pool.Release(1)
    select { case err := <-result: if err != nil { t.Fatal(err) }; case <-time.After(150 * time.Millisecond): t.Fatal("waiter did not resume") }
}
