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
	"strings"
	"testing"
)

func TestMust(t *testing.T) {
	t.Run("无错误", func(t *testing.T) {
		result := Must(42, nil)
		if result != 42 {
			t.Errorf("Must() = %v, want 42", result)
		}
	})

	t.Run("有错误应panic", func(t *testing.T) {
		defer func() {
			if r := recover(); r == nil {
				t.Errorf("Must() 应该panic")
			}
		}()
		Must(42, errors.New("test error"))
	})
}

func TestMust0(t *testing.T) {
	t.Run("无错误", func(t *testing.T) {
		Must0(nil)
	})

	t.Run("有错误应panic", func(t *testing.T) {
		defer func() {
			if r := recover(); r == nil {
				t.Errorf("Must0() 应该panic")
			}
		}()
		Must0(errors.New("test error"))
	})
}

func TestTry(t *testing.T) {
	t.Run("无错误", func(t *testing.T) {
		err := Try(func() error {
			return nil
		})
		if err != nil {
			t.Errorf("Try() = %v, want nil", err)
		}
	})

	t.Run("返回错误", func(t *testing.T) {
		testErr := errors.New("test error")
		err := Try(func() error {
			return testErr
		})
		if err != testErr {
			t.Errorf("Try() = %v, want %v", err, testErr)
		}
	})

	t.Run("捕获panic错误", func(t *testing.T) {
		err := Try(func() error {
			panic(errors.New("panic error"))
		})
		if err == nil {
			t.Errorf("Try() 应该捕获panic")
		}
	})

	t.Run("捕获panic字符串", func(t *testing.T) {
		err := Try(func() error {
			panic("panic string")
		})
		if err == nil || err.Error() != "panic string" {
			t.Errorf("Try() = %v, want panic string error", err)
		}
	})
}

func TestTryWithResult(t *testing.T) {
	t.Run("无错误", func(t *testing.T) {
		result, err := TryWithResult(func() (int, error) {
			return 42, nil
		})
		if err != nil {
			t.Errorf("TryWithResult() error = %v, want nil", err)
		}
		if result != 42 {
			t.Errorf("TryWithResult() result = %v, want 42", result)
		}
	})

	t.Run("捕获panic", func(t *testing.T) {
		result, err := TryWithResult(func() (int, error) {
			panic("test panic")
		})
		if err == nil {
			t.Errorf("TryWithResult() 应该捕获panic")
		}
		if result != 0 {
			t.Errorf("TryWithResult() result = %v, want 0", result)
		}
	})
}

func TestWrap(t *testing.T) {
	t.Run("包装错误", func(t *testing.T) {
		baseErr := errors.New("base error")
		wrapped := Wrap(baseErr, "context")

		if wrapped == nil {
			t.Errorf("Wrap() = nil, want non-nil")
		}

		if !strings.Contains(wrapped.Error(), "context") {
			t.Errorf("Wrap() 应该包含context信息")
		}

		if !errors.Is(wrapped, baseErr) {
			t.Errorf("Wrap() 应该保持错误链")
		}
	})

	t.Run("nil错误", func(t *testing.T) {
		wrapped := Wrap(nil, "context")
		if wrapped != nil {
			t.Errorf("Wrap(nil) = %v, want nil", wrapped)
		}
	})
}

func TestWrapf(t *testing.T) {
	baseErr := errors.New("base error")
	wrapped := Wrapf(baseErr, "context: %d", 42)

	if wrapped == nil {
		t.Errorf("Wrapf() = nil, want non-nil")
	}

	if !strings.Contains(wrapped.Error(), "context: 42") {
		t.Errorf("Wrapf() 应该包含格式化的context信息")
	}
}

func TestIs(t *testing.T) {
	baseErr := errors.New("base error")
	wrapped := Wrap(baseErr, "context")

	if !Is(wrapped, baseErr) {
		t.Errorf("Is() = false, want true")
	}

	otherErr := errors.New("other error")
	if Is(wrapped, otherErr) {
		t.Errorf("Is() = true, want false")
	}
}

func TestJoin(t *testing.T) {
	err1 := errors.New("error 1")
	err2 := errors.New("error 2")
	joined := Join(err1, err2)

	if joined == nil {
		t.Errorf("Join() = nil, want non-nil")
	}

	if !errors.Is(joined, err1) {
		t.Errorf("Join() 应该包含err1")
	}

	if !errors.Is(joined, err2) {
		t.Errorf("Join() 应该包含err2")
	}
}

func TestIgnoreError(t *testing.T) {
	err1 := errors.New("error 1")
	err2 := errors.New("error 2")

	t.Run("忽略指定错误", func(t *testing.T) {
		result := IgnoreError(err1, err1)
		if result != nil {
			t.Errorf("IgnoreError() = %v, want nil", result)
		}
	})

	t.Run("不忽略其他错误", func(t *testing.T) {
		result := IgnoreError(err1, err2)
		if result != err1 {
			t.Errorf("IgnoreError() = %v, want %v", result, err1)
		}
	})
}

func TestFirstError(t *testing.T) {
	err1 := errors.New("error 1")
	err2 := errors.New("error 2")

	tests := []struct {
		name string
		errs []error
		want error
	}{
		{"所有nil", []error{nil, nil}, nil},
		{"第一个非nil", []error{err1, err2}, err1},
		{"中间有非nil", []error{nil, err1, err2}, err1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FirstError(tt.errs...)
			if result != tt.want {
				t.Errorf("FirstError() = %v, want %v", result, tt.want)
			}
		})
	}
}

func TestAllErrors(t *testing.T) {
	err1 := errors.New("error 1")
	err2 := errors.New("error 2")

	result := AllErrors(nil, err1, nil, err2, nil)

	if len(result) != 2 {
		t.Errorf("AllErrors() length = %v, want 2", len(result))
	}

	if result[0] != err1 || result[1] != err2 {
		t.Errorf("AllErrors() = %v, want [err1, err2]", result)
	}
}
