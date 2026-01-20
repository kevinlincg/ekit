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

func TestReverse(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want string
	}{
		{"空字符串", "", ""},
		{"单字符", "a", "a"},
		{"英文", "hello", "olleh"},
		{"中文", "你好世界", "界世好你"},
		{"混合", "hello世界", "界世olleh"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Reverse(tt.s); got != tt.want {
				t.Errorf("Reverse() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSubstring(t *testing.T) {
	tests := []struct {
		name  string
		s     string
		start int
		end   int
		want  string
	}{
		{"正常截取", "hello", 1, 4, "ell"},
		{"从头开始", "hello", 0, 3, "hel"},
		{"到末尾", "hello", 2, 5, "llo"},
		{"负数索引", "hello", -3, -1, "ll"},
		{"中文", "你好世界", 1, 3, "好世"},
		{"越界", "hello", 0, 10, "hello"},
		{"start大于end", "hello", 3, 1, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Substring(tt.s, tt.start, tt.end); got != tt.want {
				t.Errorf("Substring() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSubstringFrom(t *testing.T) {
	tests := []struct {
		name  string
		s     string
		start int
		want  string
	}{
		{"从中间开始", "hello", 2, "llo"},
		{"从头开始", "hello", 0, "hello"},
		{"负数索引", "hello", -2, "lo"},
		{"越界", "hello", 10, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SubstringFrom(tt.s, tt.start); got != tt.want {
				t.Errorf("SubstringFrom() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPadLeft(t *testing.T) {
	tests := []struct {
		name   string
		s      string
		length int
		pad    string
		want   string
	}{
		{"填充空格", "hello", 10, " ", "     hello"},
		{"填充0", "123", 5, "0", "00123"},
		{"不需要填充", "hello", 3, " ", "hello"},
		{"中文", "你好", 5, "*", "***你好"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := PadLeft(tt.s, tt.length, tt.pad); got != tt.want {
				t.Errorf("PadLeft() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPadRight(t *testing.T) {
	tests := []struct {
		name   string
		s      string
		length int
		pad    string
		want   string
	}{
		{"填充空格", "hello", 10, " ", "hello     "},
		{"填充0", "123", 5, "0", "12300"},
		{"不需要填充", "hello", 3, " ", "hello"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := PadRight(tt.s, tt.length, tt.pad); got != tt.want {
				t.Errorf("PadRight() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPadCenter(t *testing.T) {
	tests := []struct {
		name   string
		s      string
		length int
		pad    string
		want   string
	}{
		{"偶数填充", "hello", 11, " ", "   hello   "},
		{"奇数填充", "hello", 10, " ", "  hello   "},
		{"不需要填充", "hello", 3, " ", "hello"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := PadCenter(tt.s, tt.length, tt.pad); got != tt.want {
				t.Errorf("PadCenter() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestWrapWith(t *testing.T) {
	tests := []struct {
		name    string
		s       string
		wrapper string
		want    string
	}{
		{"双引号", "hello", "\"", "\"hello\""},
		{"星号", "world", "*", "*world*"},
		{"多字符", "test", ">>", ">>test>>"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := WrapWith(tt.s, tt.wrapper); got != tt.want {
				t.Errorf("WrapWith() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestUnwrap(t *testing.T) {
	tests := []struct {
		name    string
		s       string
		wrapper string
		want    string
	}{
		{"双引号", "\"hello\"", "\"", "hello"},
		{"星号", "*world*", "*", "world"},
		{"多字符", ">>test>>", ">>", "test"},
		{"单侧", "\"hello", "\"", "hello"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Unwrap(tt.s, tt.wrapper); got != tt.want {
				t.Errorf("Unwrap() = %v, want %v", got, tt.want)
			}
		})
	}
}
