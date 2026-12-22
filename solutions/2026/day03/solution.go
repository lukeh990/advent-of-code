// Package day03
package day03

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

type cell bool

type row struct {
	cells []cell
}

type grid struct {
	rows []row
}

type point struct {
	x int
	y int
}

func Part1(input string) (string, error) {
	grid, err := parseInput(input)
	if err != nil {
		return "", err
	}

	diagonals := make(map[int][]point)

	for y := range grid.Height() {
		for x := range grid.Width() {
			cell, err := grid.GetXY(x, y)
			if err != nil {
				return "", err
			}

			if cell {
				d := x - y
				diagonals[d] = append(diagonals[d], point{x, y})
			}
		}
	}

	squares := 0

	for _, points := range diagonals {
		for i := 0; i < len(points)-1; i++ {
			for j := i + 1; j < len(points); j++ {
				A := points[i]
				D := points[j]

				B := point{D.x, A.y}
				C := point{A.x, D.y}

				gridB, err := grid.GetPoint(B)
				if err != nil {
					return "", err
				}
				gridC, err := grid.GetPoint(C)
				if err != nil {
					return "", err
				}

				if gridB && gridC {
					squares++
				}
			}
		}
	}

	return strconv.Itoa(squares), nil
}

func Part2(input string) (string, error) {
	grid, err := parseInput(input)
	if err != nil {
		return "", err
	}

	points := make([]point, 0, len(input)/2)

	for y, row := range grid.rows {
		for x, cell := range row.cells {
			if cell {
				points = append(points, point{x, y})
			}
		}
	}

	square := 0

	for i := 0; i < len(points)-1; i++ {
		for j := i + 1; j < len(points); j++ {
			A := points[i]
			D := points[j]

			dx := D.x - A.x
			dy := D.y - A.y

			// Deterministic check to make sure we don't double count slopes
			if !((dx > 0 && dy > 0) || (dx < 0 && dy < 0) || (dy == 0 && dx != 0)) {
				continue
			}

			// Prevent non-integer corners
			if (dx-dy)%2 != 0 {
				continue
			}

			B := point{(A.x + D.x - dy) / 2, (A.y + D.y + dx) / 2}
			C := point{(A.x + D.x + dy) / 2, (A.y + D.y - dx) / 2}

			// Bounds check for B & C
			if !grid.validBounds(B) || !grid.validBounds(C) {
				continue
			}

			gridB, errB := grid.GetPoint(B)
			gridC, errC := grid.GetPoint(C)

			if errB != nil {
				return "", errB
			} else if errC != nil {
				return "", errC
			}

			if gridB && gridC {
				square++
			}
		}
	}

	return strconv.Itoa(square), nil
}

func (g *grid) validBounds(point point) bool {
	width := g.Width()
	height := g.Height()

	if (0 <= point.x && point.x < width) && (0 <= point.y && point.y < height) {
		return true
	} else {
		return false
	}
}

func parseInput(input string) (*grid, error) {
	lines := strings.Split(input, "\n")
	rows := make([]row, 0, len(lines))

	lineLen := 0
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}

		row, err := parseRow(line)
		if err != nil {
			return nil, err
		}

		if lineLen == 0 {
			lineLen = len(row.cells)
		} else if lineLen != len(row.cells) {
			fmt.Printf("Invalid Row: %q\n", line)
			return nil, errors.New("line not equal")
		}

		rows = append(rows, *row)
	}

	return &grid{rows}, nil
}

func parseRow(input string) (*row, error) {
	cells := make([]cell, 0, len(input))
	for _, c := range input {
		switch c {
		case '.':
			cells = append(cells, cell(false))
		case '#':
			cells = append(cells, cell(true))
		default:
			return nil, errors.New("invalid rune in input")
		}
	}
	return &row{cells}, nil
}

func (g *grid) GetPoint(point point) (cell, error) {
	return g.GetXY(point.x, point.y)
}

func (g *grid) GetXY(x, y int) (cell, error) {
	numRows := len(g.rows)

	if y >= numRows {
		return false, errors.New("out of bounds")
	}

	row := g.rows[y]

	numCols := len(row.cells)

	if x >= numCols {
		return false, errors.New("out of bounds")
	}

	col := row.cells[x]

	return col, nil
}

func (g *grid) Height() int {
	return len(g.rows)
}

func (g *grid) Width() int {
	return len(g.rows[0].cells)
}

func (g *grid) Print() {
	for _, row := range g.rows {
		for _, cell := range row.cells {
			if cell {
				fmt.Print("#")
			} else {
				fmt.Print(".")
			}
		}
		fmt.Print("\n")
	}
	fmt.Print("\n")
}
