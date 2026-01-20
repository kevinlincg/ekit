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

package mathx

import "testing"

func TestGCD(t *testing.T) {
	tests := []struct {
		name string
		a    int
		b    int
		want int
	}{
		{"相同数", 12, 12, 12},
		{"互质", 13, 17, 1},
		{"一般情况", 48, 18, 6},
		{"一个为零", 12, 0, 12},
		{"负数", -12, 18, 6},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := GCD(tt.a, tt.b); got != tt.want {
				t.Errorf("GCD() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestLCM(t *testing.T) {
	tests := []struct {
		name string
		a    int
		b    int
		want int
	}{
		{"相同数", 12, 12, 12},
		{"互质", 13, 17, 221},
		{"一般情况", 4, 6, 12},
		{"一个为零", 12, 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := LCM(tt.a, tt.b); got != tt.want {
				t.Errorf("LCM() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIsEven(t *testing.T) {
	tests := []struct {
		name string
		n    int
		want bool
	}{
		{"偶数", 4, true},
		{"奇数", 5, false},
		{"零", 0, true},
		{"负偶数", -4, true},
		{"负奇数", -5, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsEven(tt.n); got != tt.want {
				t.Errorf("IsEven() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIsOdd(t *testing.T) {
	tests := []struct {
		name string
		n    int
		want bool
	}{
		{"偶数", 4, false},
		{"奇数", 5, true},
		{"零", 0, false},
		{"负偶数", -4, false},
		{"负奇数", -5, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsOdd(tt.n); got != tt.want {
				t.Errorf("IsOdd() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIsPrime(t *testing.T) {
	tests := []struct {
		name string
		n    int
		want bool
	}{
		{"小于2", 1, false},
		{"2", 2, true},
		{"质数", 7, true},
		{"质数", 13, true},
		{"合数", 4, false},
		{"合数", 15, false},
		{"大质数", 97, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsPrime(tt.n); got != tt.want {
				t.Errorf("IsPrime() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFactorial(t *testing.T) {
	tests := []struct {
		name string
		n    int
		want int
	}{
		{"0的阶乘", 0, 1},
		{"1的阶乘", 1, 1},
		{"5的阶乘", 5, 120},
		{"10的阶乘", 10, 3628800},
		{"负数", -1, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Factorial(tt.n); got != tt.want {
				t.Errorf("Factorial() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPow(t *testing.T) {
	tests := []struct {
		name string
		base int
		exp  int
		want int
	}{
		{"2的3次方", 2, 3, 8},
		{"5的0次方", 5, 0, 1},
		{"2的10次方", 2, 10, 1024},
		{"负指数", 2, -1, 0},
		{"10的2次方", 10, 2, 100},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Pow(tt.base, tt.exp); got != tt.want {
				t.Errorf("Pow() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestMod(t *testing.T) {
	tests := []struct {
		name string
		a    int
		b    int
		want int
	}{
		{"正数取模", 10, 3, 1},
		{"负数取模", -10, 3, 2},
		{"整除", 10, 5, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Mod(tt.a, tt.b); got != tt.want {
				t.Errorf("Mod() = %v, want %v", got, tt.want)
			}
		})
	}
}
