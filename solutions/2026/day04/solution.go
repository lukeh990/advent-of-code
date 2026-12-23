// Package day04
package day04

import (
	"errors"
	"strconv"
	"strings"
)

type BarcodeColor int

const (
	BarRed BarcodeColor = iota
	BarOrange
	BarYellow
	BarGreen
	BarBlue
	BarViolet
	BarUnkown
)

type Barcode []BarcodeColor

func Part1(input string) (string, error) {
	barcodes, _, err := parseInput(input)
	if err != nil {
		return "", nil
	}

	totalInstructions := 0

	for _, barcode := range barcodes {
		for p := 1; p <= len(barcode); p++ {
			compare := make([]BarcodeColor, len(barcode))
			wildcard := make([]int, len(barcode))

			wildcardTracker := 1

			for i := range barcode {
				compare[i] = barcode[i%p]
				if barcode[i%p] == BarUnkown {
					wildcard[i] = wildcardTracker
					wildcardTracker++
				}
			}

			if wildcardTracker != 1 {
				for i := range barcode {
					wildcard[i] = wildcard[i%p]
				}
			}

			// Start merge
			merged := false
			mergable := true

			for !merged && mergable {
				lastIndex := 0
				for i := range len(barcode) {
					if compare[i] == barcode[i] {
						lastIndex = i
						continue
					}

					if barcode[i] == BarUnkown {
						lastIndex = i
						continue
					}

					if compare[i] != 6 {
						lastIndex = i
						mergable = false
						break
					}

					backfill(&wildcard, &compare, barcode[i], wildcard[i])
					lastIndex = i
				}

				if lastIndex == len(barcode)-1 && mergable {
					merged = true
				}
			}

			if mergable && merged {
				totalInstructions += p
				break
			}
		}
	}

	return strconv.Itoa(totalInstructions), nil
}

func backfill(wildSlice *[]int, compareSlice *[]BarcodeColor, replacement BarcodeColor, wildNum int) {
	for i := range len(*wildSlice) {
		if (*wildSlice)[i] == wildNum {
			(*compareSlice)[i] = replacement
		}
	}
}

func Part2(input string) (string, error) {
	barcodes, chars, err := parseInput(input)
	if err != nil {
		return "", nil
	}

	bigAssBarcode := make(Barcode, 0, chars)

	for _, barcode := range barcodes {
		bigAssBarcode = append(bigAssBarcode, barcode...)
	}

	totalInstructions := 0

	for p := 1; p <= len(bigAssBarcode); p++ {
		compare := make([]BarcodeColor, len(bigAssBarcode))
		wildcard := make([]int, len(bigAssBarcode))

		wildcardTracker := 1

		for i := range bigAssBarcode {
			compare[i] = bigAssBarcode[i%p]
			if bigAssBarcode[i%p] == BarUnkown {
				wildcard[i] = wildcardTracker
				wildcardTracker++
			}
		}

		if wildcardTracker != 1 {
			for i := range bigAssBarcode {
				wildcard[i] = wildcard[i%p]
			}
		}

		// Start merge
		merged := false
		mergable := true

		for !merged && mergable {
			lastIndex := 0
			for i := range len(bigAssBarcode) {
				if compare[i] == bigAssBarcode[i] {
					lastIndex = i
					continue
				}

				if bigAssBarcode[i] == BarUnkown {
					lastIndex = i
					continue
				}

				if compare[i] != 6 {
					lastIndex = i
					mergable = false
					break
				}

				backfill(&wildcard, &compare, bigAssBarcode[i], wildcard[i])
				lastIndex = i
			}

			if lastIndex == len(bigAssBarcode)-1 && mergable {
				merged = true
			}
		}

		if mergable && merged {
			totalInstructions += p
			break
		}
	}

	return strconv.Itoa(totalInstructions), nil
}

func parseInput(input string) ([]Barcode, int, error) {
	lines := strings.Split(input, "\n")
	barcodes := make([]Barcode, 0, len(lines))

	chars := 0

	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}

		barcode := make([]BarcodeColor, 0, len(line))
		for _, r := range line {
			chars++
			switch r {
			case 'r':
				barcode = append(barcode, BarRed)
			case 'o':
				barcode = append(barcode, BarOrange)
			case 'y':
				barcode = append(barcode, BarYellow)
			case 'g':
				barcode = append(barcode, BarGreen)
			case 'b':
				barcode = append(barcode, BarBlue)
			case 'v':
				barcode = append(barcode, BarViolet)
			case '?':
				barcode = append(barcode, BarUnkown)
			default:
				return nil, 0, errors.New("invalid rune in sequence")
			}
		}

		barcodes = append(barcodes, barcode)
	}

	return barcodes, chars, nil
}
