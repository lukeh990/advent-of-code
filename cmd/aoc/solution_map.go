package main

import (
	"errors"
	"fmt"

	d2601 "github.com/lukeh990/advent-of-code/solutions/2026/day01"
	d2602 "github.com/lukeh990/advent-of-code/solutions/2026/day02"
	d2603 "github.com/lukeh990/advent-of-code/solutions/2026/day03"
	d2604 "github.com/lukeh990/advent-of-code/solutions/2026/day04"
)

type Solver func(string) (string, error)

type Solution struct {
	Part1 Solver
	Part2 Solver
}

var solutions = map[string]map[int]Solution{
	"2026": {
		1: {d2601.Part1, d2601.Part2},
		2: {d2602.Part1, d2602.Part2},
		3: {d2603.Part1, d2603.Part2},
		4: {d2604.Part1, d2604.Part2},
	},
}

func runPart(input, year string, day, part int) error {
	solution := solutions[year][day]

	var out string
	var err error

	switch part {
	case 1:
		out, err = solution.Part1(input)
	case 2:
		out, err = solution.Part2(input)
	default:
		return errors.New("invalid part")
	}

	if err != nil {
		fmt.Println("Error: ", err)
	}

	println(out)
	return nil
}
