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

func TestFlatten(t *testing.T) {
	tests := []struct {
		name string
		src  [][]int
		want []int
	}{
		{
			name: "正常情况",
			src:  [][]int{{1, 2}, {3, 4}, {5}},
			want: []int{1, 2, 3, 4, 5},
		},
		{
			name: "空切片",
			src:  [][]int{},
			want: []int{},
		},
		{
			name: "包含空子切片",
			src:  [][]int{{1, 2}, {}, {3}},
			want: []int{1, 2, 3},
		},
		{
			name: "单个子切片",
			src:  [][]int{{1, 2, 3}},
			want: []int{1, 2, 3},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Flatten(tt.src)
			assert.Equal(t, tt.want, result)
		})
	}
}

func TestChunk(t *testing.T) {
	tests := []struct {
		name string
		src  []int
		size int
		want [][]int
	}{
		{
			name: "正常分块",
			src:  []int{1, 2, 3, 4, 5, 6},
			size: 2,
			want: [][]int{{1, 2}, {3, 4}, {5, 6}},
		},
		{
			name: "不能整除",
			src:  []int{1, 2, 3, 4, 5},
			size: 2,
			want: [][]int{{1, 2}, {3, 4}, {5}},
		},
		{
			name: "块大小大于切片",
			src:  []int{1, 2, 3},
			size: 5,
			want: [][]int{{1, 2, 3}},
		},
		{
			name: "空切片",
			src:  []int{},
			size: 2,
			want: [][]int{},
		},
		{
			name: "块大小为0",
			src:  []int{1, 2, 3},
			size: 0,
			want: [][]int{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Chunk(tt.src, tt.size)
			assert.Equal(t, tt.want, result)
		})
	}
}
