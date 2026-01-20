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

import "strings"

// Reverse 反转字符串（支持Unicode）
func Reverse(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

// Repeat 重复字符串n次
func Repeat(s string, n int) string {
	return strings.Repeat(s, n)
}

// Substring 截取子字符串（基于字符而非字节）
// start: 开始位置（包含）
// end: 结束位置（不包含）
// 支持负数索引，-1表示最后一个字符
func Substring(s string, start, end int) string {
	runes := []rune(s)
	length := len(runes)

	// 处理负数索引
	if start < 0 {
		start = length + start
	}
	if end < 0 {
		end = length + end
	}

	// 边界检查
	if start < 0 {
		start = 0
	}
	if end > length {
		end = length
	}
	if start > end {
		return ""
	}

	return string(runes[start:end])
}

// SubstringFrom 从指定位置截取到末尾
func SubstringFrom(s string, start int) string {
	runes := []rune(s)
	length := len(runes)

	if start < 0 {
		start = length + start
	}
	if start < 0 {
		start = 0
	}
	if start >= length {
		return ""
	}

	return string(runes[start:])
}

// PadLeft 左侧填充字符串到指定长度
func PadLeft(s string, length int, pad string) string {
	if pad == "" {
		pad = " "
	}
	currentLen := Length(s)
	if currentLen >= length {
		return s
	}

	padLen := length - currentLen
	padRune := []rune(pad)[0]
	return strings.Repeat(string(padRune), padLen) + s
}

// PadRight 右侧填充字符串到指定长度
func PadRight(s string, length int, pad string) string {
	if pad == "" {
		pad = " "
	}
	currentLen := Length(s)
	if currentLen >= length {
		return s
	}

	padLen := length - currentLen
	padRune := []rune(pad)[0]
	return s + strings.Repeat(string(padRune), padLen)
}

// PadCenter 两侧填充字符串到指定长度（居中）
func PadCenter(s string, length int, pad string) string {
	if pad == "" {
		pad = " "
	}
	currentLen := Length(s)
	if currentLen >= length {
		return s
	}

	padLen := length - currentLen
	leftPad := padLen / 2
	rightPad := padLen - leftPad

	padRune := []rune(pad)[0]
	return strings.Repeat(string(padRune), leftPad) + s + strings.Repeat(string(padRune), rightPad)
}

// RemovePrefix 移除前缀（如果存在）
func RemovePrefix(s, prefix string) string {
	return strings.TrimPrefix(s, prefix)
}

// RemoveSuffix 移除后缀（如果存在）
func RemoveSuffix(s, suffix string) string {
	return strings.TrimSuffix(s, suffix)
}

// WrapWith 用指定字符串包裹
func WrapWith(s, wrapper string) string {
	return wrapper + s + wrapper
}

// Unwrap 移除两端的包裹字符串
func Unwrap(s, wrapper string) string {
	s = RemovePrefix(s, wrapper)
	s = RemoveSuffix(s, wrapper)
	return s
}
