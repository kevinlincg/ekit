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

func TestToCamelCase(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want string
	}{
		{"空字符串", "", ""},
		{"蛇形转驼峰", "hello_world", "helloWorld"},
		{"串式转驼峰", "hello-world", "helloWorld"},
		{"多单词", "hello_world_test", "helloWorldTest"},
		{"已经是驼峰", "helloWorld", "helloworld"},
		{"帕斯卡转驼峰", "HelloWorld", "helloworld"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ToCamelCase(tt.s); got != tt.want {
				t.Errorf("ToCamelCase() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestToPascalCase(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want string
	}{
		{"空字符串", "", ""},
		{"蛇形转帕斯卡", "hello_world", "HelloWorld"},
		{"串式转帕斯卡", "hello-world", "HelloWorld"},
		{"多单词", "hello_world_test", "HelloWorldTest"},
		{"驼峰转帕斯卡", "helloWorld", "Helloworld"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ToPascalCase(tt.s); got != tt.want {
				t.Errorf("ToPascalCase() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestToSnakeCase(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want string
	}{
		{"空字符串", "", ""},
		{"驼峰转蛇形", "helloWorld", "hello_world"},
		{"帕斯卡转蛇形", "HelloWorld", "hello_world"},
		{"多单词", "HelloWorldTest", "hello_world_test"},
		{"已经是蛇形", "hello_world", "hello_world"},
		{"串式转蛇形", "hello-world", "hello_world"},
		{"连续大写", "HTTPServer", "http_server"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ToSnakeCase(tt.s); got != tt.want {
				t.Errorf("ToSnakeCase() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestToKebabCase(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want string
	}{
		{"空字符串", "", ""},
		{"驼峰转串式", "helloWorld", "hello-world"},
		{"帕斯卡转串式", "HelloWorld", "hello-world"},
		{"多单词", "HelloWorldTest", "hello-world-test"},
		{"已经是串式", "hello-world", "hello-world"},
		{"蛇形转串式", "hello_world", "hello-world"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ToKebabCase(tt.s); got != tt.want {
				t.Errorf("ToKebabCase() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestToScreamingSnakeCase(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want string
	}{
		{"空字符串", "", ""},
		{"驼峰转大写蛇形", "helloWorld", "HELLO_WORLD"},
		{"帕斯卡转大写蛇形", "HelloWorld", "HELLO_WORLD"},
		{"多单词", "HelloWorldTest", "HELLO_WORLD_TEST"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ToScreamingSnakeCase(tt.s); got != tt.want {
				t.Errorf("ToScreamingSnakeCase() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestToScreamingKebabCase(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want string
	}{
		{"空字符串", "", ""},
		{"驼峰转大写串式", "helloWorld", "HELLO-WORLD"},
		{"帕斯卡转大写串式", "HelloWorld", "HELLO-WORLD"},
		{"多单词", "HelloWorldTest", "HELLO-WORLD-TEST"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ToScreamingKebabCase(tt.s); got != tt.want {
				t.Errorf("ToScreamingKebabCase() = %v, want %v", got, tt.want)
			}
		})
	}
}
