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

package errorx

import (
	"errors"
	"fmt"
)

// Must 如果错误不为nil则panic
// 用于简化必须成功的操作
func Must[T any](value T, err error) T {
	if err != nil {
		panic(err)
	}
	return value
}

// Must0 如果错误不为nil则panic（无返回值版本）
func Must0(err error) {
	if err != nil {
		panic(err)
	}
}

// Try 执行函数并捕获panic，将其转换为error
func Try(fn func() error) (err error) {
	defer func() {
		if r := recover(); r != nil {
			switch v := r.(type) {
			case error:
				err = v
			case string:
				err = errors.New(v)
			default:
				err = fmt.Errorf("panic: %v", v)
			}
		}
	}()
	return fn()
}

// TryWithResult 执行函数并捕获panic，返回结果和error
func TryWithResult[T any](fn func() (T, error)) (result T, err error) {
	defer func() {
		if r := recover(); r != nil {
			switch v := r.(type) {
			case error:
				err = v
			case string:
				err = errors.New(v)
			default:
				err = fmt.Errorf("panic: %v", v)
			}
		}
	}()
	return fn()
}

// Wrap 包装错误并添加上下文信息
func Wrap(err error, message string) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", message, err)
}

// Wrapf 包装错误并使用格式化的上下文信息
func Wrapf(err error, format string, args ...interface{}) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", fmt.Sprintf(format, args...), err)
}

// Unwrap 解包错误
func Unwrap(err error) error {
	return errors.Unwrap(err)
}

// Is 判断错误链中是否包含指定错误
func Is(err, target error) bool {
	return errors.Is(err, target)
}

// As 尝试将错误转换为指定类型
func As(err error, target interface{}) bool {
	return errors.As(err, target)
}

// Join 合并多个错误（Go 1.20+）
func Join(errs ...error) error {
	return errors.Join(errs...)
}

// IgnoreError 忽略指定的错误，返回其他错误
func IgnoreError(err error, ignored ...error) error {
	if err == nil {
		return nil
	}
	for _, ig := range ignored {
		if errors.Is(err, ig) {
			return nil
		}
	}
	return err
}

// FirstError 返回第一个非nil的错误
func FirstError(errs ...error) error {
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}

// AllErrors 收集所有非nil的错误
func AllErrors(errs ...error) []error {
	var result []error
	for _, err := range errs {
		if err != nil {
			result = append(result, err)
		}
	}
	return result
}
