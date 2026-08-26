package api

import (
	"github.com/wyw14/cry-155/internal/model"
	"github.com/wyw14/cry-155/internal/service"
	"net/http"
)

func CampaignPayload(engine *service.Engine) map[string]any {
	campaign := engine.Campaign()
	return map[string]any{"id": campaign.ID.String(), "name": campaign.Name, "state": campaign.State, "revision": campaign.Revision}
}
func CampaignResponse(w http.ResponseWriter, engine *service.Engine) {
	writeJSON(w, CampaignPayload(engine))
}
func CellPayload(cells []model.Cell) []map[string]any {
	result := make([]map[string]any, 0, len(cells))
	for _, cell := range cells {
		result = append(result, map[string]any{"id": cell.ID, "name": cell.Name, "state": cell.State, "current": cell.Current, "epoch": cell.Epoch})
	}
	return result
}
