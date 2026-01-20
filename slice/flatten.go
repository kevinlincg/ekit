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

package slice

// Flatten 将二维切片扁平化为一维切片
func Flatten[T any](src [][]T) []T {
	if len(src) == 0 {
		return []T{}
	}

	// 计算总长度
	totalLen := 0
	for _, sub := range src {
		totalLen += len(sub)
	}

	result := make([]T, 0, totalLen)
	for _, sub := range src {
		result = append(result, sub...)
	}

	return result
}

// Chunk 将切片分块，每块最多size个元素
func Chunk[T any](src []T, size int) [][]T {
	if size <= 0 {
		return [][]T{}
	}

	if len(src) == 0 {
		return [][]T{}
	}

	chunks := make([][]T, 0, (len(src)+size-1)/size)

	for i := 0; i < len(src); i += size {
		end := i + size
		if end > len(src) {
			end = len(src)
		}
		chunks = append(chunks, src[i:end])
	}

	return chunks
}
