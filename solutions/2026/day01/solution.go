// Package day01
package day01

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

type entry struct {
	key int
	val int
}

func Part1(input string) (string, error) {
	// Solution goes here

	lines := strings.Fields(input)
	nums := make([]int, 0, len(lines))
	for _, line := range lines {
		n, err := strconv.Atoi(line)
		if err != nil {
			return "", fmt.Errorf("invalid number %q: %w", line, err)
		}
		nums = append(nums, n)
	}

	scores := make(map[int]int, len(lines))

	for _, num := range nums {
		scores[num]++
	}

	entries := make([]entry, 0, len(scores))
	for k, v := range scores {
		entries = append(entries, entry{key: k, val: v})
	}

	slices.SortFunc(entries, func(a, b entry) int {
		return cmp.Compare(b.val, a.val)
	})

	top3 := entries[:min(len(entries), 3)]

	product := 1
	for _, entry := range top3 {
		product *= entry.key
	}

	return strconv.Itoa(product), nil
}

func Part2(input string) (string, error) {
	// Solution goes here

	lines := strings.Fields(input)
	nums := make([]int, 0, len(lines))
	for _, line := range lines {
		n, err := strconv.Atoi(line)
		if err != nil {
			return "", fmt.Errorf("invalid number %q: %w", line, err)
		}
		nums = append(nums, n)
	}

	scores := make(map[int]int, len(lines))

	for _, num := range nums {
		scores[num]++
	}

	entries := make([]entry, 0, len(scores))
	for k, v := range scores {
		entries = append(entries, entry{key: k, val: v})
	}

	// Only change: reverse sort order
	slices.SortFunc(entries, func(a, b entry) int {
		return cmp.Compare(a.val, b.val)
	})

	top3 := entries[:min(len(entries), 3)]

	product := 1
	for _, entry := range top3 {
		product *= entry.key
	}

	return strconv.Itoa(product), nil
}
