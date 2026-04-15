package main

import (
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"
)

func main() {
	operation := getOperationName()
	numbers := getNumbers()

	result := calculate(operation, numbers)

	fmt.Println("Result: ", result)
}

func getOperationName() string {
	var AvailableOperations = []string{"AVG", "SUM", "MED"}
	var operationName string

	for {
		fmt.Println("Enter operation name: ")
		fmt.Scan(&operationName)

		if slices.Contains(AvailableOperations, operationName) {
			break
		}

		fmt.Println("Please enter a valid operation name: ")
	}

	return operationName
}

func getNumbers() []float64 {
	var stringNumbers string

	fmt.Println("Enter numbers: ")
	fmt.Scan(&stringNumbers)

	numbers := make([]float64, len(stringNumbers))
	split := strings.Split(stringNumbers, ",")

	for _, part := range split {
		part = strings.TrimSpace(part)
		number, error := strconv.Atoi(part)

		if error != nil {
			fmt.Println(error)
		}

		numbers = append(numbers, float64(number))
	}

	return numbers
}

func calculate(operation string, numbers []float64) float64 {
	var result float64

	switch operation {
	case "AVG":
		result = average(numbers)
	case "SUM":
		result = sum(numbers)
	case "MED":
		result = median(numbers)
	}

	return result
}

func average(nums []float64) float64 {
	if len(nums) == 0 {
		return 0
	}

	sum := 0.0
	for _, n := range nums {
		sum += n
	}

	return sum / float64(len(nums))
}

func sum(nums []float64) float64 {
	total := 0.0
	for _, n := range nums {
		total += n
	}
	return total
}

func median(nums []float64) float64 {
	if len(nums) == 0 {
		return 0
	}

	sort.Float64s(nums)

	n := len(nums)
	mid := n / 2

	if n%2 == 1 {
		return nums[mid]
	}

	return (nums[mid-1] + nums[mid]) / 2.0
}
