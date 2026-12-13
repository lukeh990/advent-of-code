package day01

import "testing"

func TestPart1(t *testing.T) {
	input := `57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76`

	expected := "186276"

	result, err := Part1(input)
	if err != nil {
		t.Fatal(err)
	}

	if result != expected {
		t.Errorf("expected \"%s\", got \"%s\"", expected, result)
	}
}

func TestPart2(t *testing.T) {
	input := `57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76`

	expected := "193050"

	result, err := Part2(input)
	if err != nil {
		t.Fatal(err)
	}

	if result != expected {
		t.Errorf("expected \"%s\", got \"%s\"", expected, result)
	}
}
