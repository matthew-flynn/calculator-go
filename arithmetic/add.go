package arithmetic

func Add(numArray []float64) float64 {
	var total float64
	for _, num := range numArray {
		total += num
	}

	return total
}
