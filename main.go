package main

import "fmt"

func main() {
	result := []int{1, -2, 3, 4}
	fmt.Println(PositiveSum(result))
}

func PositiveSum(numbers []int) int {
	totalPositive := 0
	for _, number := range numbers {
		if number > 0 {
			totalPositive += number
		}
	}
	return totalPositive
}
