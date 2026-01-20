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

package mathx

import "github.com/gotomicro/ekit"

// Abs 返回绝对值
func Abs[T ekit.RealNumber](x T) T {
	if x < 0 {
		return -x
	}
	return x
}

// Max 返回多个值中的最大值
func Max[T ekit.RealNumber](values ...T) T {
	if len(values) == 0 {
		var zero T
		return zero
	}
	max := values[0]
	for _, v := range values[1:] {
		if v > max {
			max = v
		}
	}
	return max
}

// Min 返回多个值中的最小值
func Min[T ekit.RealNumber](values ...T) T {
	if len(values) == 0 {
		var zero T
		return zero
	}
	min := values[0]
	for _, v := range values[1:] {
		if v < min {
			min = v
		}
	}
	return min
}

// Clamp 将值限制在指定范围内
func Clamp[T ekit.RealNumber](value, min, max T) T {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}

// Between 检查值是否在指定范围内（包含边界）
func Between[T ekit.RealNumber](value, min, max T) bool {
	return value >= min && value <= max
}

// BetweenExclusive 检查值是否在指定范围内（不包含边界）
func BetweenExclusive[T ekit.RealNumber](value, min, max T) bool {
	return value > min && value < max
}

// Sum 计算所有值的和
func Sum[T ekit.RealNumber](values ...T) T {
	var sum T
	for _, v := range values {
		sum += v
	}
	return sum
}

// Average 计算平均值
func Average[T ekit.RealNumber](values ...T) float64 {
	if len(values) == 0 {
		return 0
	}
	sum := Sum(values...)
	return float64(sum) / float64(len(values))
}

// Sign 返回数字的符号：-1（负数），0（零），1（正数）
func Sign[T ekit.RealNumber](x T) int {
	if x > 0 {
		return 1
	}
	if x < 0 {
		return -1
	}
	return 0
}
