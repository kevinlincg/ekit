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

package randx

import (
	"strings"
	"testing"
)

func TestRandomInt(t *testing.T) {
	for i := 0; i < 100; i++ {
		result := RandomInt(0, 10)
		if result < 0 || result >= 10 {
			t.Errorf("RandomInt() = %v, 应该在[0, 10)范围内", result)
		}
	}
}

func TestRandomInt64(t *testing.T) {
	for i := 0; i < 100; i++ {
		result := RandomInt64(0, 100)
		if result < 0 || result >= 100 {
			t.Errorf("RandomInt64() = %v, 应该在[0, 100)范围内", result)
		}
	}
}

func TestRandomFloat64(t *testing.T) {
	for i := 0; i < 100; i++ {
		result := RandomFloat64(0.0, 1.0)
		if result < 0.0 || result >= 1.0 {
			t.Errorf("RandomFloat64() = %v, 应该在[0.0, 1.0)范围内", result)
		}
	}
}

func TestRandomBool(t *testing.T) {
	trueCount := 0
	falseCount := 0

	// 运行多次，统计true和false的次数
	for i := 0; i < 1000; i++ {
		if RandomBool() {
			trueCount++
		} else {
			falseCount++
		}
	}

	// 检查true和false都有出现（概率检验）
	if trueCount == 0 || falseCount == 0 {
		t.Errorf("RandomBool() 应该同时产生true和false")
	}
}

func TestRandomChoice(t *testing.T) {
	tests := []struct {
		name  string
		slice []int
	}{
		{"非空切片", []int{1, 2, 3, 4, 5}},
		{"单元素", []int{42}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := RandomChoice(tt.slice)
			found := false
			for _, v := range tt.slice {
				if v == result {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("RandomChoice() = %v, 应该在切片中", result)
			}
		})
	}
}

func TestRandomChoices(t *testing.T) {
	slice := []int{1, 2, 3, 4, 5}
	result := RandomChoices(slice, 10)

	if len(result) != 10 {
		t.Errorf("RandomChoices() length = %v, want 10", len(result))
	}

	// 检查所有元素都在原切片中
	for _, v := range result {
		found := false
		for _, original := range slice {
			if v == original {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("RandomChoices() 包含不在原切片中的元素: %v", v)
		}
	}
}

func TestRandomSample(t *testing.T) {
	slice := []int{1, 2, 3, 4, 5}
	result := RandomSample(slice, 3)

	if len(result) != 3 {
		t.Errorf("RandomSample() length = %v, want 3", len(result))
	}

	// 检查没有重复
	seen := make(map[int]bool)
	for _, v := range result {
		if seen[v] {
			t.Errorf("RandomSample() 包含重复元素: %v", v)
		}
		seen[v] = true
	}

	// 检查所有元素都在原切片中
	for _, v := range result {
		found := false
		for _, original := range slice {
			if v == original {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("RandomSample() 包含不在原切片中的元素: %v", v)
		}
	}
}

func TestShuffle(t *testing.T) {
	original := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	slice := make([]int, len(original))
	copy(slice, original)

	Shuffle(slice)

	// 检查长度不变
	if len(slice) != len(original) {
		t.Errorf("Shuffle() 改变了切片长度")
	}

	// 检查所有元素都还在（可能顺序不同）
	for _, v := range original {
		found := false
		for _, shuffled := range slice {
			if v == shuffled {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Shuffle() 丢失了元素: %v", v)
		}
	}
}

func TestRandomString(t *testing.T) {
	tests := []struct {
		name    string
		length  int
		charset string
	}{
		{"字母数字", 10, Alphanumeric},
		{"纯字母", 10, Letters},
		{"纯数字", 10, Digits},
		{"自定义", 5, "ABC"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := RandomString(tt.length, tt.charset)

			if len(result) != tt.length {
				t.Errorf("RandomString() length = %v, want %v", len(result), tt.length)
			}

			// 检查所有字符都在字符集中
			for _, c := range result {
				if !strings.ContainsRune(tt.charset, c) {
					t.Errorf("RandomString() 包含不在字符集中的字符: %c", c)
				}
			}
		})
	}
}

func TestRandomAlphanumeric(t *testing.T) {
	result := RandomAlphanumeric(10)

	if len(result) != 10 {
		t.Errorf("RandomAlphanumeric() length = %v, want 10", len(result))
	}

	for _, c := range result {
		if !strings.ContainsRune(Alphanumeric, c) {
			t.Errorf("RandomAlphanumeric() 包含非字母数字字符: %c", c)
		}
	}
}

func TestRandomLetters(t *testing.T) {
	result := RandomLetters(10)

	if len(result) != 10 {
		t.Errorf("RandomLetters() length = %v, want 10", len(result))
	}

	for _, c := range result {
		if !strings.ContainsRune(Letters, c) {
			t.Errorf("RandomLetters() 包含非字母字符: %c", c)
		}
	}
}

func TestRandomDigits(t *testing.T) {
	result := RandomDigits(10)

	if len(result) != 10 {
		t.Errorf("RandomDigits() length = %v, want 10", len(result))
	}

	for _, c := range result {
		if !strings.ContainsRune(Digits, c) {
			t.Errorf("RandomDigits() 包含非数字字符: %c", c)
		}
	}
}
