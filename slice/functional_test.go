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

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestReduce(t *testing.T) {
	tests := []struct {
		name    string
		src     []int
		initial int
		want    int
	}{
		{
			name:    "求和",
			src:     []int{1, 2, 3, 4, 5},
			initial: 0,
			want:    15,
		},
		{
			name:    "求积",
			src:     []int{1, 2, 3, 4},
			initial: 1,
			want:    24,
		},
		{
			name:    "空切片",
			src:     []int{},
			initial: 10,
			want:    10,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result int
			if tt.name == "求积" {
				result = Reduce(tt.src, tt.initial, func(acc, v int) int {
					return acc * v
				})
			} else {
				result = Reduce(tt.src, tt.initial, func(acc, v int) int {
					return acc + v
				})
			}
			assert.Equal(t, tt.want, result)
		})
	}
}

func TestEvery(t *testing.T) {
	tests := []struct {
		name string
		src  []int
		fn   func(int) bool
		want bool
	}{
		{
			name: "全部满足",
			src:  []int{2, 4, 6, 8},
			fn:   func(v int) bool { return v%2 == 0 },
			want: true,
		},
		{
			name: "部分不满足",
			src:  []int{2, 4, 5, 8},
			fn:   func(v int) bool { return v%2 == 0 },
			want: false,
		},
		{
			name: "空切片",
			src:  []int{},
			fn:   func(v int) bool { return v%2 == 0 },
			want: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Every(tt.src, tt.fn)
			assert.Equal(t, tt.want, result)
		})
	}
}

func TestSome(t *testing.T) {
	tests := []struct {
		name string
		src  []int
		fn   func(int) bool
		want bool
	}{
		{
			name: "有满足的",
			src:  []int{1, 3, 4, 5},
			fn:   func(v int) bool { return v%2 == 0 },
			want: true,
		},
		{
			name: "没有满足的",
			src:  []int{1, 3, 5, 7},
			fn:   func(v int) bool { return v%2 == 0 },
			want: false,
		},
		{
			name: "空切片",
			src:  []int{},
			fn:   func(v int) bool { return v%2 == 0 },
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Some(tt.src, tt.fn)
			assert.Equal(t, tt.want, result)
		})
	}
}

func TestCount(t *testing.T) {
	tests := []struct {
		name   string
		src    []int
		target int
		want   int
	}{
		{
			name:   "存在多个",
			src:    []int{1, 2, 3, 2, 4, 2},
			target: 2,
			want:   3,
		},
		{
			name:   "不存在",
			src:    []int{1, 3, 4, 5},
			target: 2,
			want:   0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Count(tt.src, tt.target)
			assert.Equal(t, tt.want, result)
		})
	}
}

func TestFind(t *testing.T) {
	tests := []struct {
		name      string
		src       []int
		fn        func(int) bool
		wantValue int
		wantFound bool
	}{
		{
			name:      "找到",
			src:       []int{1, 2, 3, 4, 5},
			fn:        func(v int) bool { return v > 3 },
			wantValue: 4,
			wantFound: true,
		},
		{
			name:      "未找到",
			src:       []int{1, 2, 3},
			fn:        func(v int) bool { return v > 10 },
			wantValue: 0,
			wantFound: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			value, found := Find(tt.src, tt.fn)
			assert.Equal(t, tt.wantValue, value)
			assert.Equal(t, tt.wantFound, found)
		})
	}
}

func TestFilter(t *testing.T) {
	tests := []struct {
		name string
		src  []int
		fn   func(int) bool
		want []int
	}{
		{
			name: "过滤偶数",
			src:  []int{1, 2, 3, 4, 5, 6},
			fn:   func(v int) bool { return v%2 == 0 },
			want: []int{2, 4, 6},
		},
		{
			name: "全部过滤",
			src:  []int{1, 3, 5},
			fn:   func(v int) bool { return v%2 == 0 },
			want: []int{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Filter(tt.src, tt.fn)
			assert.Equal(t, tt.want, result)
		})
	}
}

func TestTake(t *testing.T) {
	tests := []struct {
		name string
		src  []int
		n    int
		want []int
	}{
		{
			name: "正常取",
			src:  []int{1, 2, 3, 4, 5},
			n:    3,
			want: []int{1, 2, 3},
		},
		{
			name: "n大于长度",
			src:  []int{1, 2, 3},
			n:    5,
			want: []int{1, 2, 3},
		},
		{
			name: "n为0",
			src:  []int{1, 2, 3},
			n:    0,
			want: []int{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Take(tt.src, tt.n)
			assert.Equal(t, tt.want, result)
		})
	}
}

func TestDrop(t *testing.T) {
	tests := []struct {
		name string
		src  []int
		n    int
		want []int
	}{
		{
			name: "正常丢弃",
			src:  []int{1, 2, 3, 4, 5},
			n:    2,
			want: []int{3, 4, 5},
		},
		{
			name: "n大于长度",
			src:  []int{1, 2, 3},
			n:    5,
			want: []int{},
		},
		{
			name: "n为0",
			src:  []int{1, 2, 3},
			n:    0,
			want: []int{1, 2, 3},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Drop(tt.src, tt.n)
			assert.Equal(t, tt.want, result)
		})
	}
}
