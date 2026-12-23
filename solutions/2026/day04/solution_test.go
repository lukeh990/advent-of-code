package day04

import "testing"

func TestPart1(t *testing.T) {
	input := `rgbrgbrgbr
?rv
o??v???y
??bg?v??
??b?????
???`

	expected := "16"

	result, err := Part1(input)
	if err != nil {
		t.Fatal(err)
	}

	if result != expected {
		t.Errorf("expected \"%s\", got \"%s\"", expected, result)
	}
}

func TestPart2(t *testing.T) {
	input := `rgbrgbrgbr
?rv
o??v???y
??bg?v??
??b?????
???`

	expected := "16"

	result, err := Part1(input)
	if err != nil {
		t.Fatal(err)
	}

	if result != expected {
		t.Errorf("expected \"%s\", got \"%s\"", expected, result)
	}
}
