// Tayanc Karakaya 241ADB158
// Resources used: <https://share.gemini.google/NTUA2VGEOA9q>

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
	StudentName    = "Tayanc"
	StudentSurname = "Karakaya"
	StudentID      = "241ADB158"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)
func ChunkCount(n int) int {
	count := int(math.Ceil(math.Sqrt(float64(n))))

	if count < 4 {
		return 4
	}

	return count
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
func SplitChunks(nums []int, k int) [][]int {
	chunks := make([][]int, k)

	size := len(nums) / k
	remainder := len(nums) % k
	start := 0

	for i := 0; i < k; i++ {
		chunkSize := size

		if i < remainder {
			chunkSize++
		}

		chunks[i] = nums[start : start+chunkSize]
		start += chunkSize
	}

	return chunks
}

// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
// How can I merge two sorted slices in Go using two indexes without using the sort package? How should I handle the remaining elements?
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
// How can I use recursion and MergeTwo to merge multiple sorted slices efficiently in Go?
func MergeAll(chunks [][]int) []int {
	if len(chunks) == 0 {
		return nil
	}

	if len(chunks) == 1 {
		return MergeTwo(nil, chunks[0])
	}

	mid := len(chunks) / 2

	return MergeTwo(
		MergeAll(chunks[:mid]),
		MergeAll(chunks[mid:]),
	)
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
// How do goroutines and sync.WaitGroup work in Go? How can I run a sorting function concurrently for every chunk and wait until all goroutines finish without causing data races?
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

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
func ConcurrentSort(nums []int) []int {
	copied := append([]int(nil), nums...)

	k := ChunkCount(len(copied))
	chunks := SplitChunks(copied, k)

	SortChunks(chunks, SortChunk)

	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
// How can I parse integers from a multiline string in Go, skip empty lines and return an error containing the correct line number when an invalid integer is found?
func ParseNumbers(text string) ([]int, error) {
	var nums []int

	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)

		if line == "" {
			continue
		}

		n, err := strconv.Atoi(line)

		if err != nil {
			return nil, fmt.Errorf(
				"line %d: invalid integer %q", i+1, line,
			)
		}

		nums = append(nums, n)
	}

	return nums, nil
}
