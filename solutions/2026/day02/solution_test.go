package day02

import "testing"

func TestPart1(t *testing.T) {
	solutions := map[string]string{
		"obbvb":  "16",
		"roygbv": "11",
		"vbgyor": "30",
		"vvvvvv": "35",
	}

	for input, expected := range solutions {
		result, err := Part1(input)
		if err != nil {
			t.Fatal(err)
		}

		if result != expected {
			t.Errorf("expected \"%s\", got \"%s\"", expected, result)
		}
	}
}

func TestPart2(t *testing.T) {
	solutions := map[string]string{
		"rybryb":             "32",
		"vrvbvg":             "33",
		"groovyyoyo":         "55",
		"roygbvroygbvroygbv": "103",
	}

	for input, expected := range solutions {
		result, err := Part2(input)
		if err != nil {
			t.Fatal(err)
		}

		if result != expected {
			t.Errorf("expected \"%s\", got \"%s\"", expected, result)
		}
	}
}
