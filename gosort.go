// Giyosiddin Kutbiddinov 251ADB137
// Resources used: <Gemini, link:https://share.gemini.google/DdhnUvWS3I1n; https://share.gemini.google/j9Th2tisE6rp details in comments where you used them>

package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
)

// Fill in your details: plain ASCII, no spaces (for example "Anna", "Berzina", "221RDB123").
const (
	StudentName    = "Giyosiddin"
	StudentSurname = "Kutbiddinov"
	StudentID      = "251ADB137"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)
// AI Gemini prompt: ChunkCount(n int) int: It should return ceil(sqrt(n)), but never less than 4.
// link given at the top
func ChunkCount(n int) int {
	if n <= 0 {
		return 4
	}
	k := int(math.Ceil(math.Sqrt(float64(n))))
	if k < 4 {
		return 4
	}
	return k
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
// AI Gemini prompt: SplitChunks(nums []int, k int) [][]int: Split a slice into exactly k chunks
func SplitChunks(nums []int, k int) [][]int {
	chunks := make([][]int, k)
	n := len(nums)
	baseSize := n / k
	remainder := n % k

	start := 0
	for i := 0; i < k; i++ {
		size := baseSize
		if i < remainder {
			size++
		}
		chunk := make([]int, size)
		copy(chunk, nums[start:start+size])
		chunks[i] = chunk
		start += size
	}
	return chunks
}

// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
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

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
func MergeAll(chunks [][]int) []int {
	if len(chunks) == 0 {
		return []int{}
	}

	current := make([][]int, len(chunks))
	copy(current, chunks)

	for len(current) > 1 {
		var next [][]int
		for i := 0; i < len(current); i += 2 {
			if i+1 < len(current) {
				next = append(next, MergeTwo(current[i], current[i+1]))
			} else {
				next = append(next, current[i])
			}
		}
		current = next
	}

	if current[0] == nil {
		return []int{}
	}
	return current[0]
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup
	for i := range chunks {
		wg.Add(1)
		go func(c []int) {
			defer wg.Done()
			sortFn(c)
		}(chunks[i])
	}
	wg.Wait()
}

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
func ConcurrentSort(nums []int) []int {
	if len(nums) == 0 {
		return []int{}
	}
	k := ChunkCount(len(nums))
	chunks := SplitChunks(nums, k)
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// AI Gemini: asked for step-by-step implementation of ParseNumbers.
//
//	Used strings.Split, strings.TrimSpace, and strconv.Atoi with 1-based line tracking.
//
// ParseNumbers reads one integer per line from text. Blank lines are
func ParseNumbers(text string) ([]int, error) {
	lines := strings.Split(text, "\n")
	var nums []int

	for i, rawLine := range lines {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}
		val, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, line)
		}
		nums = append(nums, val)
	}

	return nums, nil
}
