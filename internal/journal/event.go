package journal

import (
	"encoding/json"
	"github.com/google/uuid"
	"github.com/wyw14/cry-155/internal/model"
	"time"
)

func NewEvent(kind string, campaign uuid.UUID, payload any) (model.Event, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return model.Event{}, err
	}
	return model.Event{ID: uuid.New(), Kind: kind, CampaignID: campaign, Payload: body, At: time.Now().UTC()}, nil
}

func Encode(event model.Event) ([]byte, error) { return json.Marshal(event) }
func Decode(data []byte) (model.Event, error) {
	var event model.Event
	err := json.Unmarshal(data, &event)
	return event, err
}
