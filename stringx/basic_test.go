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

package stringx

import "testing"

func TestIsEmpty(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want bool
	}{
		{"空字符串", "", true},
		{"非空字符串", "hello", false},
		{"空格", " ", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsEmpty(tt.s); got != tt.want {
				t.Errorf("IsEmpty() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIsBlank(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want bool
	}{
		{"空字符串", "", true},
		{"空格", " ", true},
		{"多个空格", "   ", true},
		{"制表符", "\t", true},
		{"换行符", "\n", true},
		{"混合空白", " \t\n ", true},
		{"非空白", "hello", false},
		{"包含非空白", " hello ", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsBlank(tt.s); got != tt.want {
				t.Errorf("IsBlank() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDefaultIfEmpty(t *testing.T) {
	tests := []struct {
		name       string
		s          string
		defaultStr string
		want       string
	}{
		{"空字符串返回默认值", "", "default", "default"},
		{"非空返回原值", "hello", "default", "hello"},
		{"空格返回原值", " ", "default", " "},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := DefaultIfEmpty(tt.s, tt.defaultStr); got != tt.want {
				t.Errorf("DefaultIfEmpty() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDefaultIfBlank(t *testing.T) {
	tests := []struct {
		name       string
		s          string
		defaultStr string
		want       string
	}{
		{"空字符串返回默认值", "", "default", "default"},
		{"空格返回默认值", " ", "default", "default"},
		{"非空返回原值", "hello", "default", "hello"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := DefaultIfBlank(tt.s, tt.defaultStr); got != tt.want {
				t.Errorf("DefaultIfBlank() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestLength(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want int
	}{
		{"空字符串", "", 0},
		{"英文", "hello", 5},
		{"中文", "你好", 2},
		{"混合", "hello你好", 7},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Length(tt.s); got != tt.want {
				t.Errorf("Length() = %v, want %v", got, tt.want)
			}
		})
	}
}
