package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Println("Welcome to the Simple Calculator")
	fmt.Println("Choose an operation:")
	fmt.Println("1. Add")

	if scanner.Scan() {
		input := scanner.Text()
		num, err := strconv.ParseInt(input, 10, 64)
		if err != nil {
			fmt.Println("Error parsing int:", err)
			return
		}

		switch {
		case num == 1:
			fmt.Println("Enter numbers")

			if scanner.Scan() {
				input := scanner.Text()
				numArray := parseInputAsFloats(input)
				total := add(numArray)
				fmt.Println(total)
			}
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "Error reading input:", err)
	}
}

func parseInputAsFloats(input string) []float64 {
	strArray := strings.Split(input, " ")

	var numArray []float64

	for _, str := range strArray {
		num, err := strconv.ParseFloat(str, 64)
		if err != nil {
			fmt.Println("Error parsing string:", err)
			continue
		}

		numArray = append(numArray, num)
	}

	return numArray
}

func add(numArray []float64) float64 {
	var total float64
	for _, num := range numArray {
		total += num
	}

	return total
}
