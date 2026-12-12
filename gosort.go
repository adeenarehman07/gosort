// Adeena Rehman 251ADB241
// Resources used: Claude (AI, Anthropic); conversation link: https://claude.ai/share/1025027e-b9c8-4928-9303-80cd062128db ; Tour of Go (go.dev/tour)

package main

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
)

// Fill in your details: plain ASCII, no spaces (for example "Anna", "Berzina", "221RDB123").
const (
	StudentName    = "Adeena"
	StudentSurname = "Rehman"
	StudentID      = "251ADB241"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is my own code.

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.
func ChunkCount(n int) int {
	// AI (Claude): prompt "how can i find ceil(sqrt(n)) in Go without floats by increasing k until k*k >= n with a minimumresult of 4" Link: https://claude.ai/share/1025027e-b9c8-4928-9303-80cd062128db
	//   I used the idea of counting k up until k*k >= n (no floating point needed).
	k := 0
	for k*k < n {
		k++
	}
	if k < 4 {
		return 4
	}
	return k
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.
func SplitChunks(nums []int, k int) [][]int {
	// AI (Claude): prompt "how do i split a Go slice into exactly k chunks with bigger The chunks first and sizes differing by at most 1" Link: https://claude.ai/share/1025027e-b9c8-4928-9303-80cd062128db
	//   I used the idea: size = len/k, and the first (len%k) chunks get one extra.
	chunks := make([][]int, k)
	size := len(nums) / k
	extra := len(nums) % k
	start := 0
	for i := 0; i < k; i++ {
		length := size
		if i < extra {
			length++
		}
		chunks[i] = nums[start : start+length]
		start += length
	}
	return chunks
}

// MergeTwo merges two sorted slices into one new sorted slice.
func MergeTwo(a, b []int) []int {
	// AI (Claude): prompt "how can i merge two sorted go slices using two indexes without changing the original slices" Link: https://claude.ai/share/1025027e-b9c8-4928-9303-80cd062128db
	//   I used the two-index idea: always take the smaller front element.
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
	// One of the slices is used up; whatever is left in the other goes at the end.
	result = append(result, a[i:]...)
	result = append(result, b[j:]...)
	return result
}

// MergeAll merges any number of sorted chunks into one sorted slice.
func MergeAll(chunks [][]int) []int {
	// AI (Claude): prompt "how can i use MergeTwo to merge many sorted chunks in pairs round by round" Link: https://claude.ai/share/1025027e-b9c8-4928-9303-80cd062128db
	//   I used the idea of merging the chunks in pairs, round after round, with
	//   MergeTwo. This is faster than merging one chunk at a time into a growing result.
	if len(chunks) == 0 {
		return nil
	}
	for len(chunks) > 1 {
		var next [][]int
		for i := 0; i < len(chunks); i += 2 {
			if i+1 < len(chunks) {
				next = append(next, MergeTwo(chunks[i], chunks[i+1]))
			} else {
				next = append(next, chunks[i]) // odd one out waits for the next round
			}
		}
		chunks = next
	}
	return MergeTwo(chunks[0], nil) // MergeTwo makes a fresh copy
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.
func SortChunks(chunks [][]int, sortFn func([]int)) {
	// AI (Claude): prompt "how do i sort each chunk in its own goroutine and use sync.WaitGroup to wait for all chunks" Link: https://claude.ai/share/1025027e-b9c8-4928-9303-80cd062128db
	//   I used the WaitGroup idea (Add before go, Done in the goroutine, Wait at the end).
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

// ConcurrentSort returns a new sorted slice with the numbers from nums.
// nums itself does not change.
func ConcurrentSort(nums []int) []int {
	// AI (Claude): prompt "why do I need to copy nums before splitting it into chunks and sorting them in go" Link: https://claude.ai/share/1025027e-b9c8-4928-9303-80cd062128db
	//   I used the idea of copying nums first, because the chunks share memory with it.
	numsCopy := make([]int, len(nums))
	copy(numsCopy, nums)

	k := ChunkCount(len(numsCopy))
	chunks := SplitChunks(numsCopy, k)
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number.
func ParseNumbers(text string) ([]int, error) {
	// AI (Claude): prompt "how ti split text into lines in go, trim spaces, skip blank lines, use strconv.Atoi, and show the correct line numbe r for an invalid value" Link: https://claude.ai/share/1025027e-b9c8-4928-9303-80cd062128db
	//   I used the idea of numbering lines from i+1 so blank lines still count.
	var nums []int
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		n, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, line)
		}
		nums = append(nums, n)
	}
	return nums, nil
}
