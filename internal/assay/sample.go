package assay

import (
	"github.com/wyw14/cry-155/internal/model"
	"sort"
	"time"
)

type Registry struct{ samples []model.Sample }

func NewRegistry() *Registry { return &Registry{samples: make([]model.Sample, 0, 32)} }
func (r *Registry) Add(sample model.Sample) error {
	if err := model.ValidateSample(sample); err != nil {
		return err
	}
	r.samples = append(r.samples, sample)
	return nil
}
func (r *Registry) Recent(since time.Time) []model.Sample {
	result := make([]model.Sample, 0)
	for _, sample := range r.samples {
		if sample.RecordedAt.After(since) {
			result = append(result, sample)
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].RecordedAt.Before(result[j].RecordedAt) })
	return result
}
