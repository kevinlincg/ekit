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

import "testing"

func TestAbs(t *testing.T) {
	tests := []struct {
		name string
		x    int
		want int
	}{
		{"正数", 5, 5},
		{"负数", -5, 5},
		{"零", 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Abs(tt.x); got != tt.want {
				t.Errorf("Abs() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestMax(t *testing.T) {
	tests := []struct {
		name   string
		values []int
		want   int
	}{
		{"单个值", []int{5}, 5},
		{"多个值", []int{1, 5, 3, 2, 4}, 5},
		{"负数", []int{-1, -5, -3}, -1},
		{"混合", []int{-5, 0, 10, -3}, 10},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Max(tt.values...); got != tt.want {
				t.Errorf("Max() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestMin(t *testing.T) {
	tests := []struct {
		name   string
		values []int
		want   int
	}{
		{"单个值", []int{5}, 5},
		{"多个值", []int{1, 5, 3, 2, 4}, 1},
		{"负数", []int{-1, -5, -3}, -5},
		{"混合", []int{-5, 0, 10, -3}, -5},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Min(tt.values...); got != tt.want {
				t.Errorf("Min() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestClamp(t *testing.T) {
	tests := []struct {
		name  string
		value int
		min   int
		max   int
		want  int
	}{
		{"在范围内", 5, 0, 10, 5},
		{"小于最小值", -5, 0, 10, 0},
		{"大于最大值", 15, 0, 10, 10},
		{"等于最小值", 0, 0, 10, 0},
		{"等于最大值", 10, 0, 10, 10},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Clamp(tt.value, tt.min, tt.max); got != tt.want {
				t.Errorf("Clamp() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestBetween(t *testing.T) {
	tests := []struct {
		name  string
		value int
		min   int
		max   int
		want  bool
	}{
		{"在范围内", 5, 0, 10, true},
		{"等于最小值", 0, 0, 10, true},
		{"等于最大值", 10, 0, 10, true},
		{"小于最小值", -1, 0, 10, false},
		{"大于最大值", 11, 0, 10, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Between(tt.value, tt.min, tt.max); got != tt.want {
				t.Errorf("Between() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSum(t *testing.T) {
	tests := []struct {
		name   string
		values []int
		want   int
	}{
		{"空数组", []int{}, 0},
		{"单个值", []int{5}, 5},
		{"多个值", []int{1, 2, 3, 4, 5}, 15},
		{"负数", []int{-1, -2, -3}, -6},
		{"混合", []int{-5, 0, 10, -3}, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Sum(tt.values...); got != tt.want {
				t.Errorf("Sum() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAverage(t *testing.T) {
	tests := []struct {
		name   string
		values []int
		want   float64
	}{
		{"空数组", []int{}, 0},
		{"单个值", []int{5}, 5},
		{"多个值", []int{1, 2, 3, 4, 5}, 3},
		{"带小数", []int{1, 2, 3, 4}, 2.5},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Average(tt.values...); got != tt.want {
				t.Errorf("Average() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSign(t *testing.T) {
	tests := []struct {
		name string
		x    int
		want int
	}{
		{"正数", 5, 1},
		{"负数", -5, -1},
		{"零", 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Sign(tt.x); got != tt.want {
				t.Errorf("Sign() = %v, want %v", got, tt.want)
			}
		})
	}
}
