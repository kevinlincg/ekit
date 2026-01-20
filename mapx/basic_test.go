// Copyright 2021 gotomicro
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package mapx

import (
	"sort"
	"testing"
)

func TestKeys(t *testing.T) {
	m := map[string]int{"a": 1, "b": 2, "c": 3}
	keys := Keys(m)
	sort.Strings(keys)

	expected := []string{"a", "b", "c"}
	if len(keys) != len(expected) {
		t.Errorf("Keys() length = %v, want %v", len(keys), len(expected))
	}
	for i, k := range keys {
		if k != expected[i] {
			t.Errorf("Keys()[%d] = %v, want %v", i, k, expected[i])
		}
	}
}

func TestValues(t *testing.T) {
	m := map[string]int{"a": 1, "b": 2, "c": 3}
	values := Values(m)
	sort.Ints(values)

	expected := []int{1, 2, 3}
	if len(values) != len(expected) {
		t.Errorf("Values() length = %v, want %v", len(values), len(expected))
	}
	for i, v := range values {
		if v != expected[i] {
			t.Errorf("Values()[%d] = %v, want %v", i, v, expected[i])
		}
	}
}

func TestContainsKey(t *testing.T) {
	m := map[string]int{"a": 1, "b": 2}

	tests := []struct {
		name string
		key  string
		want bool
	}{
		{"存在的键", "a", true},
		{"不存在的键", "c", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ContainsKey(m, tt.key); got != tt.want {
				t.Errorf("ContainsKey() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestContainsValue(t *testing.T) {
	m := map[string]int{"a": 1, "b": 2}

	tests := []struct {
		name  string
		value int
		want  bool
	}{
		{"存在的值", 1, true},
		{"不存在的值", 3, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ContainsValue(m, tt.value); got != tt.want {
				t.Errorf("ContainsValue() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIsEmpty(t *testing.T) {
	tests := []struct {
		name string
		m    map[string]int
		want bool
	}{
		{"空map", map[string]int{}, true},
		{"非空map", map[string]int{"a": 1}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsEmpty(tt.m); got != tt.want {
				t.Errorf("IsEmpty() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestClone(t *testing.T) {
	m := map[string]int{"a": 1, "b": 2}
	cloned := Clone(m)

	// 修改原map不应该影响克隆的map
	m["a"] = 100

	if cloned["a"] != 1 {
		t.Errorf("Clone() 修改原map影响了克隆的map")
	}
}

func TestMerge(t *testing.T) {
	m1 := map[string]int{"a": 1, "b": 2}
	m2 := map[string]int{"b": 3, "c": 4}
	m3 := map[string]int{"c": 5, "d": 6}

	result := Merge(m1, m2, m3)

	expected := map[string]int{"a": 1, "b": 3, "c": 5, "d": 6}
	if len(result) != len(expected) {
		t.Errorf("Merge() length = %v, want %v", len(result), len(expected))
	}
	for k, v := range expected {
		if result[k] != v {
			t.Errorf("Merge()[%s] = %v, want %v", k, result[k], v)
		}
	}
}

func TestFilter(t *testing.T) {
	m := map[string]int{"a": 1, "b": 2, "c": 3, "d": 4}

	// 过滤出值大于2的
	result := Filter(m, func(k string, v int) bool {
		return v > 2
	})

	expected := map[string]int{"c": 3, "d": 4}
	if len(result) != len(expected) {
		t.Errorf("Filter() length = %v, want %v", len(result), len(expected))
	}
	for k, v := range expected {
		if result[k] != v {
			t.Errorf("Filter()[%s] = %v, want %v", k, result[k], v)
		}
	}
}

func TestMap(t *testing.T) {
	m := map[string]int{"a": 1, "b": 2, "c": 3}

	// 将值乘以2
	result := Map(m, func(k string, v int) int {
		return v * 2
	})

	expected := map[string]int{"a": 2, "b": 4, "c": 6}
	if len(result) != len(expected) {
		t.Errorf("Map() length = %v, want %v", len(result), len(expected))
	}
	for k, v := range expected {
		if result[k] != v {
			t.Errorf("Map()[%s] = %v, want %v", k, result[k], v)
		}
	}
}

func TestInvert(t *testing.T) {
	m := map[string]int{"a": 1, "b": 2, "c": 3}
	result := Invert(m)

	expected := map[int]string{1: "a", 2: "b", 3: "c"}
	if len(result) != len(expected) {
		t.Errorf("Invert() length = %v, want %v", len(result), len(expected))
	}
	for k, v := range expected {
		if result[k] != v {
			t.Errorf("Invert()[%d] = %v, want %v", k, result[k], v)
		}
	}
}

func TestGetOrDefault(t *testing.T) {
	m := map[string]int{"a": 1, "b": 2}

	tests := []struct {
		name         string
		key          string
		defaultValue int
		want         int
	}{
		{"存在的键", "a", 100, 1},
		{"不存在的键", "c", 100, 100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := GetOrDefault(m, tt.key, tt.defaultValue); got != tt.want {
				t.Errorf("GetOrDefault() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestToSliceAndFromSlice(t *testing.T) {
	m := map[string]int{"a": 1, "b": 2, "c": 3}

	// 转换为切片
	slice := ToSlice(m)
	if len(slice) != 3 {
		t.Errorf("ToSlice() length = %v, want 3", len(slice))
	}

	// 从切片创建map
	result := FromSlice(slice)
	if len(result) != len(m) {
		t.Errorf("FromSlice() length = %v, want %v", len(result), len(m))
	}
	for k, v := range m {
		if result[k] != v {
			t.Errorf("FromSlice()[%s] = %v, want %v", k, result[k], v)
		}
	}
}
