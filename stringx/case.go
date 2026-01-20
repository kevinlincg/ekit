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

import (
	"strings"
	"unicode"
)

// ToCamelCase 转换为驼峰命名（首字母小写）
// 例如: "hello_world" -> "helloWorld", "hello-world" -> "helloWorld"
func ToCamelCase(s string) string {
	if s == "" {
		return s
	}

	words := splitWords(s)
	if len(words) == 0 {
		return s
	}

	result := strings.ToLower(words[0])
	for i := 1; i < len(words); i++ {
		result += capitalizeWord(words[i])
	}
	return result
}

// ToPascalCase 转换为帕斯卡命名（首字母大写的驼峰）
// 例如: "hello_world" -> "HelloWorld", "hello-world" -> "HelloWorld"
func ToPascalCase(s string) string {
	if s == "" {
		return s
	}

	words := splitWords(s)
	if len(words) == 0 {
		return s
	}

	var result string
	for _, word := range words {
		result += capitalizeWord(word)
	}
	return result
}

// ToSnakeCase 转换为蛇形命名（小写，下划线分隔）
// 例如: "HelloWorld" -> "hello_world", "helloWorld" -> "hello_world"
func ToSnakeCase(s string) string {
	if s == "" {
		return s
	}

	words := splitCamelCase(s)
	return strings.ToLower(strings.Join(words, "_"))
}

// ToKebabCase 转换为串式命名（小写，连字符分隔）
// 例如: "HelloWorld" -> "hello-world", "helloWorld" -> "hello-world"
func ToKebabCase(s string) string {
	if s == "" {
		return s
	}

	words := splitCamelCase(s)
	return strings.ToLower(strings.Join(words, "-"))
}

// ToScreamingSnakeCase 转换为大写蛇形命名（大写，下划线分隔）
// 例如: "HelloWorld" -> "HELLO_WORLD", "helloWorld" -> "HELLO_WORLD"
func ToScreamingSnakeCase(s string) string {
	if s == "" {
		return s
	}

	words := splitCamelCase(s)
	return strings.ToUpper(strings.Join(words, "_"))
}

// ToScreamingKebabCase 转换为大写串式命名（大写，连字符分隔）
// 例如: "HelloWorld" -> "HELLO-WORLD", "helloWorld" -> "HELLO-WORLD"
func ToScreamingKebabCase(s string) string {
	if s == "" {
		return s
	}

	words := splitCamelCase(s)
	return strings.ToUpper(strings.Join(words, "-"))
}

// splitWords 将字符串按常见分隔符分割成单词
func splitWords(s string) []string {
	// 替换常见分隔符为空格
	s = strings.ReplaceAll(s, "_", " ")
	s = strings.ReplaceAll(s, "-", " ")
	s = strings.ReplaceAll(s, ".", " ")

	// 按空格分割并过滤空字符串
	parts := strings.Fields(s)
	return parts
}

// splitCamelCase 将驼峰命名分割成单词
func splitCamelCase(s string) []string {
	if s == "" {
		return nil
	}

	var words []string
	var currentWord strings.Builder

	runes := []rune(s)
	for i := 0; i < len(runes); i++ {
		r := runes[i]

		// 遇到分隔符，保存当前单词并跳过分隔符
		if r == '_' || r == '-' || r == '.' || r == ' ' {
			if currentWord.Len() > 0 {
				words = append(words, currentWord.String())
				currentWord.Reset()
			}
			continue
		}

		// 遇到大写字母
		if unicode.IsUpper(r) {
			// 如果当前单词不为空，且不是连续大写，则保存当前单词
			if currentWord.Len() > 0 {
				// 检查是否是连续大写（如 "HTTP"）
				if i+1 < len(runes) && unicode.IsLower(runes[i+1]) {
					words = append(words, currentWord.String())
					currentWord.Reset()
				}
			}
		}

		currentWord.WriteRune(r)
	}

	if currentWord.Len() > 0 {
		words = append(words, currentWord.String())
	}

	return words
}

// capitalizeWord 将单词首字母大写，其余小写
func capitalizeWord(word string) string {
	if word == "" {
		return word
	}
	runes := []rune(word)
	runes[0] = unicode.ToUpper(runes[0])
	for i := 1; i < len(runes); i++ {
		runes[i] = unicode.ToLower(runes[i])
	}
	return string(runes)
}
