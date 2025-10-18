package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type operationMap struct {
	operation   func([]float64) float64
	instruction string
}

var operations = []operationMap{
	{
		operation:   add,
		instruction: "Add",
	},
	{
		operation:   subtract,
		instruction: "Subtract",
	},
	{
		operation:   multiply,
		instruction: "Multiply",
	},
	{
		operation:   divide,
		instruction: "Divide",
	},
}

func main() {
	fmt.Println("Welcome to the Simple Calculator")
	chooseOperation()
}

func chooseOperation() {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("Choose an operation:")

	for i, operation := range operations {
		fmt.Printf("%d. %s\n", i+1, operation.instruction)
	}

	if scanner.Scan() {
		input := scanner.Text()
		num, err := strconv.Atoi(input)
		if err != nil {
			fmt.Println("Please choose a valid operation")
			chooseOperation()
		}

		operationToGet := num - 1

		if operationToGet <= 0 || operationToGet >= len(operations) {
			fmt.Println("Please choose a valid operation")
			chooseOperation()
		}

		selectedOperation := operations[num-1]
		scan(scanner, selectedOperation.operation)
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "Error reading input:", err)
	}

	chooseOperation()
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
