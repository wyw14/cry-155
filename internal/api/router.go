package api

import (
	"encoding/json"
	"github.com/go-chi/chi/v5"
	"github.com/wyw14/cry-155/internal/service"
	"net/http"
)

func NewRouter(engine *service.Engine) http.Handler {
	r := chi.NewRouter()
	r.Get("/healthz", engine.HealthHandler)
	r.Get("/api/campaigns", engine.CampaignsHandler)
	r.Get("/api/cells", engine.CellsHandler)
	r.Get("/api/electrolyte", engine.ElectrolyteHandler)
	r.Get("/api/harvest", engine.HarvestHandler)
	r.Get("/api/incidents", engine.IncidentsHandler)
	r.Get("/", page("cells.html"))
	r.Get("/cells.html", page("cells.html"))
	r.Get("/electrolyte.html", page("electrolyte.html"))
	r.Get("/harvest.html", page("harvest.html"))
	r.Get("/incidents.html", page("incidents.html"))
	return r
}
func page(name string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) { http.ServeFile(w, r, "web/"+name) }
}
func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(value)
}
