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

func TestCapitalize(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want string
	}{
		{"空字符串", "", ""},
		{"小写", "hello", "Hello"},
		{"大写", "HELLO", "Hello"},
		{"混合", "hELLO", "Hello"},
		{"中文", "你好", "你好"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Capitalize(tt.s); got != tt.want {
				t.Errorf("Capitalize() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCapitalizeFirst(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want string
	}{
		{"空字符串", "", ""},
		{"小写", "hello", "Hello"},
		{"大写", "HELLO", "HELLO"},
		{"混合", "hELLO", "HELLO"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := CapitalizeFirst(tt.s); got != tt.want {
				t.Errorf("CapitalizeFirst() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestUncapitalize(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want string
	}{
		{"空字符串", "", ""},
		{"大写", "HELLO", "hELLO"},
		{"小写", "hello", "hello"},
		{"混合", "Hello", "hello"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Uncapitalize(tt.s); got != tt.want {
				t.Errorf("Uncapitalize() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSwapCase(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want string
	}{
		{"空字符串", "", ""},
		{"小写", "hello", "HELLO"},
		{"大写", "HELLO", "hello"},
		{"混合", "HeLLo", "hEllO"},
		{"带数字", "Hello123", "hELLO123"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SwapCase(tt.s); got != tt.want {
				t.Errorf("SwapCase() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestTrimSpace(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want string
	}{
		{"无空格", "hello", "hello"},
		{"前后空格", "  hello  ", "hello"},
		{"制表符", "\thello\t", "hello"},
		{"换行符", "\nhello\n", "hello"},
		{"混合", " \t\nhello\n\t ", "hello"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := TrimSpace(tt.s); got != tt.want {
				t.Errorf("TrimSpace() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestTrim(t *testing.T) {
	tests := []struct {
		name   string
		s      string
		cutset string
		want   string
	}{
		{"去除星号", "***hello***", "*", "hello"},
		{"去除多种字符", "[]hello[]", "[]", "hello"},
		{"部分匹配", "*hello*world*", "*", "hello*world"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Trim(tt.s, tt.cutset); got != tt.want {
				t.Errorf("Trim() = %v, want %v", got, tt.want)
			}
		})
	}
}
