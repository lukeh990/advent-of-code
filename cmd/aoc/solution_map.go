package main

import (
	"errors"

	d2601 "github.com/lukeh990/advent-of-code/solutions/2026/day01"
)

type Solver func(string) (string, error)

type Solution struct {
	Part1 Solver
	Part2 Solver
}

var solutions = map[string]map[int]Solution{
	"2026": {
		1: {d2601.Part1, d2601.Part2},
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
		return err
	}

	println(out)
	return nil
}
