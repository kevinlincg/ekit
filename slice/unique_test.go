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

func TestUnique(t *testing.T) {
	tests := []struct {
		name string
		src  []int
		want []int
	}{
		{
			name: "无重复",
			src:  []int{1, 2, 3, 4},
			want: []int{1, 2, 3, 4},
		},
		{
			name: "有重复",
			src:  []int{1, 2, 2, 3, 3, 4},
			want: []int{1, 2, 3, 4},
		},
		{
			name: "全部重复",
			src:  []int{1, 1, 1, 1},
			want: []int{1},
		},
		{
			name: "空切片",
			src:  []int{},
			want: []int{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Unique(tt.src)
			assert.Equal(t, tt.want, result)
		})
	}
}

func TestUniqueFunc(t *testing.T) {
	tests := []struct {
		name string
		src  []int
		want []int
	}{
		{
			name: "无重复",
			src:  []int{1, 2, 3, 4},
			want: []int{1, 2, 3, 4},
		},
		{
			name: "有重复",
			src:  []int{1, 2, 2, 3, 3, 4},
			want: []int{1, 2, 3, 4},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := UniqueFunc(tt.src, func(a, b int) bool {
				return a == b
			})
			assert.Equal(t, tt.want, result)
		})
	}
}
