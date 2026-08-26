package crane

import (
    "context"
    "testing"
    "time"
    "github.com/google/uuid"
    "github.com/wyw14/cry-155/internal/model"
)

func TestRejectedLiftReturnsCraneAdmission(t *testing.T) {
    dispatcher := NewDispatcher(NewPool(5))
    plan := model.HarvestPlan{ID: uuid.New(), CampaignID: uuid.New(), Cathodes: []string{"A"}, Weight: 3}
    if err := dispatcher.Dispatch(context.Background(), plan, func() error { return context.Canceled }); err == nil { t.Fatal("proof failure was ignored") }
    finished := make(chan error, 1)
    go func() { finished <- dispatcher.Dispatch(context.Background(), plan, func() error { return nil }) }()
    select { case err := <-finished: if err != nil { t.Fatal(err) }; case <-time.After(150 * time.Millisecond): t.Fatal("crane admission leaked after proof failure") }
}
