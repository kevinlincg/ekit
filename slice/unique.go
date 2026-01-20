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

package slice

// Unique 对切片去重，保持原有顺序
func Unique[T comparable](src []T) []T {
	seen := make(map[T]struct{}, len(src))
	result := make([]T, 0, len(src))

	for _, v := range src {
		if _, ok := seen[v]; !ok {
			seen[v] = struct{}{}
			result = append(result, v)
		}
	}

	return result
}

// UniqueFunc 使用自定义函数对切片去重，保持原有顺序
func UniqueFunc[T any](src []T, equal equalFunc[T]) []T {
	result := make([]T, 0, len(src))

	for _, v := range src {
		found := false
		for _, r := range result {
			if equal(v, r) {
				found = true
				break
			}
		}
		if !found {
			result = append(result, v)
		}
	}

	return result
}
