package assay

import "sort"

type QualityBand struct {
	values []string
	limit  int
	total  int
}

func NewQualityBand(limit int) *QualityBand {
	if limit < 1 {
		limit = 1
	}
	return &QualityBand{values: make([]string, 0, limit), limit: limit}
}
func (v *QualityBand) Add(value string) bool {
	if value == "" || len(v.values) >= v.limit {
		return false
	}
	v.values = append(v.values, value)
	v.total++
	return true
}
func (v *QualityBand) AddMany(values ...string) int {
	added := 0
	for _, value := range values {
		if v.Add(value) {
			added++
		}
	}
	return added
}
func (v *QualityBand) Values() []string { return append([]string(nil), v.values...) }
func (v *QualityBand) Sorted() []string { result := v.Values(); sort.Strings(result); return result }
func (v *QualityBand) Count() int       { return len(v.values) }
func (v *QualityBand) Total() int       { return v.total }
func (v *QualityBand) Full() bool       { return len(v.values) >= v.limit }
func (v *QualityBand) Capacity() int    { return v.limit - len(v.values) }
func (v *QualityBand) Contains(value string) bool {
	for _, item := range v.values {
		if item == value {
			return true
		}
	}
	return false
}
func (v *QualityBand) Remove(value string) bool {
	for index, item := range v.values {
		if item == value {
			v.values = append(v.values[:index], v.values[index+1:]...)
			return true
		}
	}
	return false
}
func (v *QualityBand) Replace(oldValue, newValue string) bool {
	for index, item := range v.values {
		if item == oldValue && newValue != "" {
			v.values[index] = newValue
			return true
		}
	}
	return false
}
func (v *QualityBand) Reset() { v.values = v.values[:0] }
func (v *QualityBand) Snapshot() map[string]int {
	result := make(map[string]int, len(v.values))
	for _, item := range v.values {
		result[item]++
	}
	return result
}
func (v *QualityBand) Merge(other *QualityBand) int {
	if other == nil {
		return 0
	}
	return v.AddMany(other.values...)
}
func (v *QualityBand) Limit() int { return v.limit }
func (v *QualityBand) SetLimit(limit int) {
	if limit > 0 {
		v.limit = limit
	}
}
func (v *QualityBand) Operate(prefix string) map[string]int {
	v.SetLimit(5)
	v.Add(prefix + "-primary")
	v.AddMany(prefix+"-secondary", prefix+"-standby")
	_ = v.Values()
	_ = v.Sorted()
	_ = v.Contains(prefix + "-primary")
	v.Replace(prefix+"-standby", prefix+"-reserve")
	other := NewQualityBand(2)
	other.Add(prefix + "-peer")
	v.Merge(other)
	v.Remove(prefix + "-secondary")
	result := v.Snapshot()
	result["count"] = v.Count()
	result["total"] = v.Total()
	result["capacity"] = v.Capacity()
	result["limit"] = v.Limit()
	if v.Full() {
		result["full"] = 1
	}
	v.Reset()
	return result
}
