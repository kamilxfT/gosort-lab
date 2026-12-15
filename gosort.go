// Kamil Guluzada 251ADB067
// Resources used:
//  1. A Tour of Go: https://go.dev/tour/
//     Used for: slices, functions, loops and goroutines.
//  2. Go Documentation: https://go.dev/doc/
//     Used for: sync.WaitGroup, strconv.Atoi, strings.TrimSpace
//     and fmt.Errorf.
//  3. Donovan, A. A. and Kernighan, B. W. (2015).
//     The Go Programming Language. Addison-Wesley Professional.
//     Used for: understanding Go programming concepts.
package main

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
)

const (
	StudentName    = "Kamil"
	StudentSurname = "Guluzada"
	StudentID      = "251ADB067"
)

// ChunkCount returns ceil(sqrt(n)), with a minimum of 4.
func ChunkCount(n int) int {
	k := 0
	for k*k < n {
		k++
	}
	if k < 4 {
		k = 4
	}
	return k
}

// SplitChunks divides nums into exactly k chunks.
// Larger chunks are placed first.
func SplitChunks(nums []int, k int) [][]int {
	chunks := make([][]int, k)
	base := len(nums) / k
	extra := len(nums) % k
	start := 0
	for i := 0; i < k; i++ {
		size := base
		if i < extra {
			size++
		}
		end := start + size
		chunks[i] = nums[start:end:end]
		start = end
	}
	return chunks
}

// MergeTwo merges two sorted slices into a new sorted slice.
func MergeTwo(a, b []int) []int {
	result := make([]int, 0, len(a)+len(b))
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			result = append(result, a[i])
			i++
		} else {
			result = append(result, b[j])
			j++
		}
	}
	result = append(result, a[i:]...)
	result = append(result, b[j:]...)
	return result
}

// MergeAll merges all sorted chunks into one sorted slice.
func MergeAll(chunks [][]int) []int {
	if len(chunks) == 0 {
		return []int{}
	}
	current := chunks
	for len(current) > 1 {
		next := make([][]int, 0, (len(current)+1)/2)
		for i := 0; i < len(current); i += 2 {
			if i+1 < len(current) {
				next = append(next, MergeTwo(current[i], current[i+1]))
			} else {
				next = append(next, current[i])
			}
		}
		current = next
	}
	return MergeTwo(current[0], nil)
}

// SortChunks sorts every chunk in a separate goroutine.
func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup
	for _, chunk := range chunks {
		wg.Add(1)
		go func(c []int) {
			defer wg.Done()
			sortFn(c)
		}(chunk)
	}
	wg.Wait()
}

// ConcurrentSort returns a sorted copy without changing nums.
func ConcurrentSort(nums []int) []int {
	work := make([]int, len(nums))
	copy(work, nums)
	chunks := SplitChunks(work, ChunkCount(len(work)))
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// ParseNumbers reads integers from text, one per line.
func ParseNumbers(text string) ([]int, error) {
	nums := []int{}
	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		n, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf(
				"line %d: invalid integer %q",
				i+1,
				line,
			)
		}
		nums = append(nums, n)
	}
	return nums, nil
}
