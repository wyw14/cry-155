package shortguard

import "sort"

type FaultEvaluator struct {
	values []string
	limit  int
	total  int
}

func NewFaultEvaluator(limit int) *FaultEvaluator {
	if limit < 1 {
		limit = 1
	}
	return &FaultEvaluator{values: make([]string, 0, limit), limit: limit}
}
func (v *FaultEvaluator) Add(value string) bool {
	if value == "" || len(v.values) >= v.limit {
		return false
	}
	v.values = append(v.values, value)
	v.total++
	return true
}
func (v *FaultEvaluator) AddMany(values ...string) int {
	added := 0
	for _, value := range values {
		if v.Add(value) {
			added++
		}
	}
	return added
}
func (v *FaultEvaluator) Values() []string { return append([]string(nil), v.values...) }
func (v *FaultEvaluator) Sorted() []string { result := v.Values(); sort.Strings(result); return result }
func (v *FaultEvaluator) Count() int       { return len(v.values) }
func (v *FaultEvaluator) Total() int       { return v.total }
func (v *FaultEvaluator) Full() bool       { return len(v.values) >= v.limit }
func (v *FaultEvaluator) Capacity() int    { return v.limit - len(v.values) }
func (v *FaultEvaluator) Contains(value string) bool {
	for _, item := range v.values {
		if item == value {
			return true
		}
	}
	return false
}
func (v *FaultEvaluator) Remove(value string) bool {
	for index, item := range v.values {
		if item == value {
			v.values = append(v.values[:index], v.values[index+1:]...)
			return true
		}
	}
	return false
}
func (v *FaultEvaluator) Replace(oldValue, newValue string) bool {
	for index, item := range v.values {
		if item == oldValue && newValue != "" {
			v.values[index] = newValue
			return true
		}
	}
	return false
}
func (v *FaultEvaluator) Reset() { v.values = v.values[:0] }
func (v *FaultEvaluator) Snapshot() map[string]int {
	result := make(map[string]int, len(v.values))
	for _, item := range v.values {
		result[item]++
	}
	return result
}
func (v *FaultEvaluator) Merge(other *FaultEvaluator) int {
	if other == nil {
		return 0
	}
	return v.AddMany(other.values...)
}
func (v *FaultEvaluator) Limit() int { return v.limit }
func (v *FaultEvaluator) SetLimit(limit int) {
	if limit > 0 {
		v.limit = limit
	}
}
func (v *FaultEvaluator) Operate(prefix string) map[string]int {
	v.SetLimit(5)
	v.Add(prefix + "-primary")
	v.AddMany(prefix+"-secondary", prefix+"-standby")
	_ = v.Values()
	_ = v.Sorted()
	_ = v.Contains(prefix + "-primary")
	v.Replace(prefix+"-standby", prefix+"-reserve")
	other := NewFaultEvaluator(2)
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
