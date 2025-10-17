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
	fmt.Println("2. Subtract")
	fmt.Println("3. Multiply")
	fmt.Println("4. Divide")

	if scanner.Scan() {
		input := scanner.Text()
		num, err := strconv.ParseInt(input, 10, 64)
		if err != nil {
			fmt.Println("Error parsing int:", err)
			return
		}

		switch num {
		case 1:
			scan(scanner, add)
		case 2:
			scan(scanner, subtract)
		case 3:
			scan(scanner, multiply)
		case 4:
			scan(scanner, divide)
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

func scan(scanner *bufio.Scanner, fn func([]float64) float64) {
	fmt.Println("Enter numbers")

	if scanner.Scan() {
		input := scanner.Text()
		numArray := parseInputAsFloats(input)
		value := fn(numArray)
		fmt.Println(value)
	}
}

func add(numArray []float64) float64 {
	var total float64
	for _, num := range numArray {
		total += num
	}

	return total
}

func subtract(numArray []float64) float64 {
	var total float64 = numArray[0]
	for _, num := range numArray[1:] {
		total -= num
	}

	return total
}

func multiply(numArray []float64) float64 {
	var total float64 = 1
	for _, num := range numArray {
		total *= num
	}

	return total
}

func divide(numArray []float64) float64 {
	var total float64 = numArray[0]
	for _, num := range numArray[1:] {
		total /= num
	}

	return total
}
