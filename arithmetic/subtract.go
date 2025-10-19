package arithmetic

func Subtract(numArray []float64) float64 {
	var total float64 = numArray[0]
	for _, num := range numArray[1:] {
		total -= num
	}

	return total
}
