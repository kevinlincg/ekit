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

// Integer 整数约束
type Integer interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64
}

// GCD 计算最大公约数（Greatest Common Divisor）
func GCD[T Integer](a, b T) T {
	a, b = Abs(a), Abs(b)
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// LCM 计算最小公倍数（Least Common Multiple）
func LCM[T Integer](a, b T) T {
	if a == 0 || b == 0 {
		return 0
	}
	a, b = Abs(a), Abs(b)
	return a * b / GCD(a, b)
}

// IsEven 判断是否为偶数
func IsEven[T Integer](n T) bool {
	return n%2 == 0
}

// IsOdd 判断是否为奇数
func IsOdd[T Integer](n T) bool {
	return n%2 != 0
}

// IsPrime 判断是否为质数
func IsPrime[T Integer](n T) bool {
	if n < 2 {
		return false
	}
	if n == 2 {
		return true
	}
	if n%2 == 0 {
		return false
	}
	// 只需要检查到 sqrt(n)
	for i := T(3); i*i <= n; i += 2 {
		if n%i == 0 {
			return false
		}
	}
	return true
}

// Factorial 计算阶乘
func Factorial[T Integer](n T) T {
	if n < 0 {
		return 0
	}
	if n == 0 || n == 1 {
		return 1
	}
	result := T(1)
	for i := T(2); i <= n; i++ {
		result *= i
	}
	return result
}

// Pow 计算整数幂（快速幂算法）
func Pow[T Integer](base, exp T) T {
	if exp < 0 {
		return 0
	}
	if exp == 0 {
		return 1
	}
	result := T(1)
	for exp > 0 {
		if exp%2 == 1 {
			result *= base
		}
		base *= base
		exp /= 2
	}
	return result
}

// Mod 取模运算（确保结果为非负数）
func Mod[T Integer](a, b T) T {
	m := a % b
	if m < 0 {
		if b < 0 {
			m -= b
		} else {
			m += b
		}
	}
	return m
}
