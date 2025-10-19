package arithmetic

import "testing"

func TestAddOneToOne(t *testing.T) {
	numbers := []float64{1, 1}
	var want float64 = 2
	total := Add(numbers)

	if total != want {
		t.Errorf(`Add({1, 1}) = %f, want match for %f, nil`, total, want)
	}
}

func TestAddSeriesOfFloats(t *testing.T) {
	numbers := []float64{22.34, 96.29, 67.89}
	var want float64 = 186.52
	total := Add(numbers)

	if total != want {
		t.Errorf(`Add({1, 1}) = %f, want match for %f, nil`, total, want)
	}
}

func TestAddNegativeNumbers(t *testing.T) {
	numbers := []float64{-5, -9, -1, -25}
	var want float64 = -40
	total := Add(numbers)

	if total != want {
		t.Errorf(`Add({1, 1}) = %f, want match for %f, nil`, total, want)
	}
}
