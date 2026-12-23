// Package day02
package day02

import (
	"errors"
	"fmt"
	"strconv"
	"unicode"
)

type WaypointColor int

const (
	WaypointRed WaypointColor = iota
	WaypointOrange
	WaypointYellow
	WaypointGreen
	WaypointBlue
	WaypointViolet
	InvalidWaypoint
)

func Part1(input string) (string, error) {
	instructions, err := parseWaypoints(input)
	if err != nil {
		return "", err
	}

	currentColor := WaypointRed
	distance := 0
	for _, inst := range instructions {
		if currentColor == inst {
			currentColor = advanceBy(currentColor, &distance, 6)
			continue
		}

		difference := int(inst - currentColor)
		if difference < 0 {
			difference += 6
		}
		currentColor = advanceBy(currentColor, &distance, difference)
	}

	return strconv.Itoa(distance), nil
}

type distanceTable struct {
	r int
	o int
	y int
	g int
	b int
	v int
}

var distances = map[WaypointColor]distanceTable{
	WaypointRed:    {6, 1, 2, 3, 4, 5},
	WaypointOrange: {5, 6, 1, 2, 3, 4},
	WaypointYellow: {4, 5, 6, 1, 2, 3},
	WaypointGreen:  {3, 4, 5, 6, 1, 2},
	WaypointBlue:   {2, 3, 4, 5, 6, 1},
	WaypointViolet: {1, 2, 3, 4, 5, 6},
}

func Part2(input string) (string, error) {
	fmt.Println("In: ", input)
	instructions, err := parseWaypoints(input)
	if err != nil {
		return "", err
	}

	currentWaypoint := WaypointRed
	distanceCollect := 0

	for len(instructions) > 0 {
		distanceLookup := distances[currentWaypoint]
		largestDist, err := largestDist(distanceLookup, instructions)
		if err != nil {
			return "", err
		}

		if 0 > largestDist.index && largestDist.index >= len(instructions) {
			return "", errors.New("out-of-bounds")
		}

		instructions[largestDist.index] = instructions[len(instructions)-1]
		instructions[len(instructions)-1] = InvalidWaypoint
		instructions = instructions[:len(instructions)-1]
		currentWaypoint = advanceBy(currentWaypoint, &distanceCollect, largestDist.distance)
	}

	return strconv.Itoa(distanceCollect), nil
}

type distPair struct {
	distance int
	index    int
}

func largestDist(table distanceTable, instructions []WaypointColor) (distPair, error) {
	largest := distPair{0, 0}
	for i, inst := range instructions {
		dist := distUtility(table, inst)
		if dist > largest.distance {
			largest = distPair{dist, i}
		}
	}

	if largest == (distPair{0, 0}) {
		return largest, errors.New("unable to find largest distance")
	}
	return largest, nil
}

func distUtility(table distanceTable, instruction WaypointColor) int {
	var dist int
	switch instruction {
	case WaypointRed:
		dist = table.r
	case WaypointOrange:
		dist = table.o
	case WaypointYellow:
		dist = table.y
	case WaypointGreen:
		dist = table.g
	case WaypointBlue:
		dist = table.b
	case WaypointViolet:
		dist = table.v
	}
	return dist
}

func advanceBy(current WaypointColor, dist *int, num int) WaypointColor {
	if dist == nil {
		return InvalidWaypoint
	}

	advanced := (int(current) + num) % 6
	*dist += num
	return WaypointColor(advanced)
}

func runeToColor(symbol rune) WaypointColor {
	switch symbol {
	case 'r':
		return WaypointRed
	case 'o':
		return WaypointOrange
	case 'y':
		return WaypointYellow
	case 'g':
		return WaypointGreen
	case 'b':
		return WaypointBlue
	case 'v':
		return WaypointViolet
	}

	return InvalidWaypoint
}

func parseWaypoints(input string) ([]WaypointColor, error) {
	instructions := make([]WaypointColor, 0, len(input))
	for _, r := range input {
		if unicode.IsSpace(r) {
			continue
		}

		color := runeToColor(r)

		if color == InvalidWaypoint {
			fmt.Println("Bad Rune: ", string(r))
			return nil, errors.New("invalid waypoint")
		}

		instructions = append(instructions, color)
	}

	return instructions, nil
}
