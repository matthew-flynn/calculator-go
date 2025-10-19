package arithmetic

import "testing"

func TestSubtractTwoNumbers(t *testing.T) {
	numbers := []float64{5, 2}
	var want float64 = 3
	total := Subtract(numbers)

	if total != want {
		t.Errorf(`5 - 2 = %f, want match for %f, nil`, total, want)
	}
}

func TestSubtractSeriesOfFloats(t *testing.T) {
	numbers := []float64{22.34, 96.29, 67.89}
	var want float64 = -141.84
	total := Subtract(numbers)

	if total != want {
		t.Errorf(`22.34 - 96.29 - 67.89 = %f, want match for %f, nil`, total, want)
	}
}

func TestSubtractNegativeNumbers(t *testing.T) {
	numbers := []float64{-5, -9, -1, -25}
	var want float64 = 30
	total := Subtract(numbers)

	if total != want {
		t.Errorf(`-5 - -9 - -1 - -25 = %f, want match for %f, nil`, total, want)
	}
}
