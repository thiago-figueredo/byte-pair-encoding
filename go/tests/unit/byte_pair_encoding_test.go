package src_test

import (
	"testing"

	"github.com/thiago-figueredo/byte-pair-encoding/go/pkg"
)

func TestBytePairEncode(t *testing.T) {
	t.Run("should return an empty array when encoding an empty string", func(t *testing.T) {
		bytePair := pkg.NewBytePair()
		result, err := bytePair.Encode("", nil)

		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		if len(result) != 0 {
			t.Errorf("expected empty array, got %v", result)
		}
	})

	t.Run("should not replace byte pair when text has no byte pair repeated", func(t *testing.T) {
		text := "abcdefghijklmnopqrstuvwxyz"
		bytePair := pkg.NewBytePair()
		result, err := bytePair.Encode(text, nil)

		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		expected := stringToCodePoints(text)

		if !equalSlices(result, expected) {
			t.Errorf("expected %v, got %v", expected, result)
		}
	})

	t.Run("should replace one byte pair repeated", func(t *testing.T) {
		text := "aabbaaccddee"
		bytePair := pkg.NewBytePair()
		result, err := bytePair.Encode(text, nil)

		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		expected := stringToCodePoints("fbbfccddee")

		if !equalSlices(result, expected) {
			t.Errorf("expected %v, got %v", expected, result)
		}
	})

	t.Run("should replace multiple byte pair repeated", func(t *testing.T) {
		text := "aabbaaccbbee"
		bytePair := pkg.NewBytePair()
		result, err := bytePair.Encode(text, nil)

		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		expected := stringToCodePoints("fgfccgee")

		if !equalSlices(result, expected) {
			t.Errorf("expected %v, got %v", expected, result)
		}
	})

	t.Run("should recursively replace byte pairs", func(t *testing.T) {
		text := "aaabdaaabac"
		bytePair := pkg.NewBytePair()
		result, err := bytePair.Encode(text, nil)

		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		expected := stringToCodePoints("gdgac")

		if !equalSlices(result, expected) {
			t.Errorf("expected %v, got %v", expected, result)
		}
	})
}

func stringToCodePoints(s string) []int {
	result := make([]int, 0, len(s))
	for _, r := range s {
		result = append(result, int(r))
	}
	return result
}

func equalSlices(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
