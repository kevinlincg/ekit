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

// Keys 获取map的所有键
func Keys[K comparable, V any](m map[K]V) []K {
	keys := make([]K, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

// Values 获取map的所有值
func Values[K comparable, V any](m map[K]V) []V {
	values := make([]V, 0, len(m))
	for _, v := range m {
		values = append(values, v)
	}
	return values
}

// ContainsKey 检查键是否存在
func ContainsKey[K comparable, V any](m map[K]V, key K) bool {
	_, ok := m[key]
	return ok
}

// ContainsValue 检查值是否存在
func ContainsValue[K comparable, V comparable](m map[K]V, value V) bool {
	for _, v := range m {
		if v == value {
			return true
		}
	}
	return false
}

// IsEmpty 检查map是否为空
func IsEmpty[K comparable, V any](m map[K]V) bool {
	return len(m) == 0
}

// Size 返回map的大小
func Size[K comparable, V any](m map[K]V) int {
	return len(m)
}

// Clone 克隆一个map（浅拷贝）
func Clone[K comparable, V any](m map[K]V) map[K]V {
	result := make(map[K]V, len(m))
	for k, v := range m {
		result[k] = v
	}
	return result
}

// Merge 合并多个map，后面的会覆盖前面的
func Merge[K comparable, V any](maps ...map[K]V) map[K]V {
	result := make(map[K]V)
	for _, m := range maps {
		for k, v := range m {
			result[k] = v
		}
	}
	return result
}

// Filter 过滤map，保留满足条件的键值对
func Filter[K comparable, V any](m map[K]V, fn func(K, V) bool) map[K]V {
	result := make(map[K]V)
	for k, v := range m {
		if fn(k, v) {
			result[k] = v
		}
	}
	return result
}

// Map 转换map的值
func Map[K comparable, V any, R any](m map[K]V, fn func(K, V) R) map[K]R {
	result := make(map[K]R, len(m))
	for k, v := range m {
		result[k] = fn(k, v)
	}
	return result
}

// MapKeys 转换map的键
func MapKeys[K comparable, V any, NK comparable](m map[K]V, fn func(K, V) NK) map[NK]V {
	result := make(map[NK]V, len(m))
	for k, v := range m {
		result[fn(k, v)] = v
	}
	return result
}

// Invert 反转键值（值变键，键变值）
func Invert[K comparable, V comparable](m map[K]V) map[V]K {
	result := make(map[V]K, len(m))
	for k, v := range m {
		result[v] = k
	}
	return result
}

// GetOrDefault 获取值，如果不存在则返回默认值
func GetOrDefault[K comparable, V any](m map[K]V, key K, defaultValue V) V {
	if v, ok := m[key]; ok {
		return v
	}
	return defaultValue
}

// KeyValuePair 键值对
type KeyValuePair[K comparable, V any] struct {
	Key   K
	Value V
}

// ToSlice 转换为键值对切片
func ToSlice[K comparable, V any](m map[K]V) []KeyValuePair[K, V] {
	result := make([]KeyValuePair[K, V], 0, len(m))
	for k, v := range m {
		result = append(result, KeyValuePair[K, V]{Key: k, Value: v})
	}
	return result
}

// FromSlice 从键值对切片创建map
func FromSlice[K comparable, V any](pairs []KeyValuePair[K, V]) map[K]V {
	result := make(map[K]V, len(pairs))
	for _, pair := range pairs {
		result[pair.Key] = pair.Value
	}
	return result
}
