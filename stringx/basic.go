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

import "unicode"

// IsEmpty 检查字符串是否为空
func IsEmpty(s string) bool {
	return len(s) == 0
}

// IsNotEmpty 检查字符串是否不为空
func IsNotEmpty(s string) bool {
	return len(s) > 0
}

// IsBlank 检查字符串是否为空白（空字符串或只包含空白字符）
func IsBlank(s string) bool {
	if len(s) == 0 {
		return true
	}
	for _, r := range s {
		if !unicode.IsSpace(r) {
			return false
		}
	}
	return true
}

// IsNotBlank 检查字符串是否不为空白
func IsNotBlank(s string) bool {
	return !IsBlank(s)
}

// DefaultIfEmpty 如果字符串为空，返回默认值
func DefaultIfEmpty(s, defaultStr string) string {
	if IsEmpty(s) {
		return defaultStr
	}
	return s
}

// DefaultIfBlank 如果字符串为空白，返回默认值
func DefaultIfBlank(s, defaultStr string) string {
	if IsBlank(s) {
		return defaultStr
	}
	return s
}

// Length 返回字符串的字符数（而不是字节数）
func Length(s string) int {
	return len([]rune(s))
}

// ByteLength 返回字符串的字节数
func ByteLength(s string) int {
	return len(s)
}
