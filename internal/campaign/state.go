package campaign

import (
	"github.com/wyw14/cry-155/internal/model"
	"sync"
)

type Registry struct {
	mu    sync.RWMutex
	items map[string]model.Campaign
}

func NewRegistry() *Registry { return &Registry{items: make(map[string]model.Campaign)} }
func (r *Registry) Put(campaign model.Campaign) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.items[campaign.ID.String()] = campaign
}
func (r *Registry) Get(id string) (model.Campaign, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	c, ok := r.items[id]
	return c, ok
}
func (r *Registry) List() []model.Campaign {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]model.Campaign, 0, len(r.items))
	for _, campaign := range r.items {
		result = append(result, campaign)
	}
	return result
}
