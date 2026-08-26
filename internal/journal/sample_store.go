package journal

import "github.com/wyw14/cry-155/internal/model"

type SampleStore struct{ samples []model.Sample }

func NewSampleStore() *SampleStore { return &SampleStore{samples: make([]model.Sample, 0, 32)} }
func (s *SampleStore) Put(sample model.Sample) {
	sample.Raw = append([]byte(nil), sample.Raw...)
	s.samples = append(s.samples, sample)
}
func (s *SampleStore) All() []model.Sample {
	result := make([]model.Sample, len(s.samples))
	copy(result, s.samples)
	return result
}
