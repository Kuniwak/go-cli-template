package fizzbuzz

import (
	"math"
	"strconv"
	"testing"

	"pgregory.net/rapid"
)

func FuzzFizzBuzz(f *testing.F) {
	f.Fuzz(rapid.MakeFuzz(func(t *rapid.T) {
		// Arrange
		n := rapid.IntRange(1, math.MaxInt).Draw(t, "0 < n")

		// Act
		actual := FizzBuzz(n)

		// Assert
		var expected string
		if n%3 == 0 && n%5 == 0 {
			expected = "FizzBuzz"
		} else if n%3 == 0 && n%5 != 0 {
			expected = "Fizz"
		} else if n%3 != 0 && n%5 == 0 {
			expected = "Buzz"
		} else {
			expected = strconv.Itoa(n)
		}
		if expected != actual {
			t.Errorf("want %q, got %q", expected, actual)
		}
	}))
}
