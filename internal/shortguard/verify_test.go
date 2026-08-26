package shortguard

import (
    "context"
    "testing"
    "github.com/wyw14/cry-155/internal/model"
)

func TestStoppingCampaignDrainsShortMonitorSafely(t *testing.T) {
    stream := NewAlertStream()
    result := make(chan bool, 1)
    go func() { result <- stream.Publish(context.Background(), model.Incident{CellID: 1}) }()
    stream.Stop()
    if <-result { t.Fatal("publisher should observe stream shutdown") }
}
