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

// Reduce 对切片进行归约操作
func Reduce[T any, R any](src []T, initial R, fn func(R, T) R) R {
	result := initial
	for _, v := range src {
		result = fn(result, v)
	}
	return result
}

// Every 检查切片中所有元素是否都满足条件
func Every[T any](src []T, fn func(T) bool) bool {
	for _, v := range src {
		if !fn(v) {
			return false
		}
	}
	return true
}

// Some 检查切片中是否有元素满足条件
func Some[T any](src []T, fn func(T) bool) bool {
	for _, v := range src {
		if fn(v) {
			return true
		}
	}
	return false
}

// Count 计算切片中元素出现的次数
func Count[T comparable](src []T, target T) int {
	count := 0
	for _, v := range src {
		if v == target {
			count++
		}
	}
	return count
}

// CountFunc 使用自定义函数计算满足条件的元素数量
func CountFunc[T any](src []T, fn func(T) bool) int {
	count := 0
	for _, v := range src {
		if fn(v) {
			count++
		}
	}
	return count
}

// Find 查找第一个满足条件的元素
func Find[T any](src []T, fn func(T) bool) (T, bool) {
	for _, v := range src {
		if fn(v) {
			return v, true
		}
	}
	var zero T
	return zero, false
}

// FindLast 查找最后一个满足条件的元素
func FindLast[T any](src []T, fn func(T) bool) (T, bool) {
	for i := len(src) - 1; i >= 0; i-- {
		if fn(src[i]) {
			return src[i], true
		}
	}
	var zero T
	return zero, false
}

// Filter 过滤切片，保留满足条件的元素
func Filter[T any](src []T, fn func(T) bool) []T {
	result := make([]T, 0, len(src))
	for _, v := range src {
		if fn(v) {
			result = append(result, v)
		}
	}
	return result
}

// Reject 过滤切片，移除满足条件的元素
func Reject[T any](src []T, fn func(T) bool) []T {
	result := make([]T, 0, len(src))
	for _, v := range src {
		if !fn(v) {
			result = append(result, v)
		}
	}
	return result
}

// Take 取前n个元素
func Take[T any](src []T, n int) []T {
	if n <= 0 {
		return []T{}
	}
	if n >= len(src) {
		return append([]T{}, src...)
	}
	return append([]T{}, src[:n]...)
}

// TakeWhile 取满足条件的前面元素，直到遇到第一个不满足的
func TakeWhile[T any](src []T, fn func(T) bool) []T {
	result := make([]T, 0)
	for _, v := range src {
		if !fn(v) {
			break
		}
		result = append(result, v)
	}
	return result
}

// Drop 丢弃前n个元素
func Drop[T any](src []T, n int) []T {
	if n <= 0 {
		return append([]T{}, src...)
	}
	if n >= len(src) {
		return []T{}
	}
	return append([]T{}, src[n:]...)
}

// DropWhile 丢弃满足条件的前面元素，直到遇到第一个不满足的
func DropWhile[T any](src []T, fn func(T) bool) []T {
	i := 0
	for i < len(src) && fn(src[i]) {
		i++
	}
	return append([]T{}, src[i:]...)
}
