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
	"math/rand"
	"time"
)

func init() {
	rand.Seed(time.Now().UnixNano())
}

// RandomInt 生成[min, max)范围内的随机整数
func RandomInt(min, max int) int {
	if min >= max {
		return min
	}
	return rand.Intn(max-min) + min
}

// RandomInt64 生成[min, max)范围内的随机int64
func RandomInt64(min, max int64) int64 {
	if min >= max {
		return min
	}
	return rand.Int63n(max-min) + min
}

// RandomFloat64 生成[min, max)范围内的随机浮点数
func RandomFloat64(min, max float64) float64 {
	if min >= max {
		return min
	}
	return min + rand.Float64()*(max-min)
}

// RandomBool 生成随机布尔值
func RandomBool() bool {
	return rand.Intn(2) == 1
}

// RandomChoice 从切片中随机选择一个元素
func RandomChoice[T any](slice []T) T {
	var zero T
	if len(slice) == 0 {
		return zero
	}
	return slice[rand.Intn(len(slice))]
}

// RandomChoices 从切片中随机选择n个元素（可能重复）
func RandomChoices[T any](slice []T, n int) []T {
	if len(slice) == 0 || n <= 0 {
		return []T{}
	}
	result := make([]T, n)
	for i := 0; i < n; i++ {
		result[i] = slice[rand.Intn(len(slice))]
	}
	return result
}

// RandomSample 从切片中随机抽取n个不重复的元素
func RandomSample[T any](slice []T, n int) []T {
	if len(slice) == 0 || n <= 0 {
		return []T{}
	}
	if n >= len(slice) {
		// 如果要抽取的数量大于等于切片长度，返回打乱后的切片
		result := make([]T, len(slice))
		copy(result, slice)
		Shuffle(result)
		return result
	}

	// 使用Fisher-Yates洗牌算法的部分洗牌
	result := make([]T, len(slice))
	copy(result, slice)

	for i := 0; i < n; i++ {
		j := RandomInt(i, len(result))
		result[i], result[j] = result[j], result[i]
	}
	return result[:n]
}

// Shuffle 打乱切片（Fisher-Yates洗牌算法）
func Shuffle[T any](slice []T) {
	rand.Shuffle(len(slice), func(i, j int) {
		slice[i], slice[j] = slice[j], slice[i]
	})
}

const (
	// LettersLower 小写字母
	LettersLower = "abcdefghijklmnopqrstuvwxyz"
	// LettersUpper 大写字母
	LettersUpper = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	// Letters 所有字母
	Letters = LettersLower + LettersUpper
	// Digits 数字
	Digits = "0123456789"
	// Alphanumeric 字母和数字
	Alphanumeric = Letters + Digits
	// AlphanumericLower 小写字母和数字
	AlphanumericLower = LettersLower + Digits
	// AlphanumericUpper 大写字母和数字
	AlphanumericUpper = LettersUpper + Digits
)

// RandomString 生成指定长度的随机字符串，使用给定的字符集
func RandomString(length int, charset string) string {
	if length <= 0 {
		return ""
	}
	if charset == "" {
		charset = Alphanumeric
	}

	result := make([]byte, length)
	for i := 0; i < length; i++ {
		result[i] = charset[rand.Intn(len(charset))]
	}
	return string(result)
}

// RandomAlphanumeric 生成指定长度的随机字母数字字符串
func RandomAlphanumeric(length int) string {
	return RandomString(length, Alphanumeric)
}

// RandomLetters 生成指定长度的随机字母字符串
func RandomLetters(length int) string {
	return RandomString(length, Letters)
}

// RandomDigits 生成指定长度的随机数字字符串
func RandomDigits(length int) string {
	return RandomString(length, Digits)
}
