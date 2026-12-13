// Package aoc
package main

import (
	"flag"
	"fmt"
	"os"

	config "github.com/lukeh990/advent-of-code/internal/config"
	input "github.com/lukeh990/advent-of-code/internal/input"
)

var (
	dayFlag              int
	part1Flag, part2Flag bool
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	println(`Advent of Code Solutions
Copyright (C) 2026 Luke Harding <luke@lukeh990.net>
Thishis program comes with ABSOLUTELY NO WARRANTY
This is free software, and you are welcome to redistribute it under certain conditions
`)

	config, err := config.Load()
	if err != nil {
		return err
	}
	flags()

	fmt.Printf("Year: %s\n", config.AocYear)
	fmt.Printf("Day: %02d\n", dayFlag)
	fmt.Printf("Part 1: %t\n", part1Flag)
	fmt.Printf("Part 2: %t\n", part2Flag)

	println("\nLoading input...")
	input, err := input.Load(dayFlag, config)
	if err != nil {
		return err
	}

	if part1Flag {
		println("\nPart 1...\n")
		runPart(input, config.AocYear, dayFlag, 1)
	}

	if part2Flag {
		println("\nPart 2...\n")
		runPart(input, config.AocYear, dayFlag, 2)
	}

	return nil
}

func flags() {
	flag.IntVar(&dayFlag, "day", 1, "AOC Day")
	flag.BoolVar(&part1Flag, "part1", false, "Run Part 1 of the solution")
	flag.BoolVar(&part2Flag, "part2", false, "Run Part 2 of the solution")

	flag.Parse()
}
