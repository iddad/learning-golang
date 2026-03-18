package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

/**
 * Sort the slice
 */
func BubbleSort(numbers []int) {
	sliceLen := len(numbers)
	for i := 0; i < sliceLen; i++ {
		for j := 0; j < sliceLen-i-1; j++ {
			if numbers[j+1] < numbers[j] {
				Swap(numbers, j)
			}
		}
	}
}

/**
 * Swap two numbers in the slice
 */
func Swap(numbers []int, index int) {
	numbers[index], numbers[index+1] = numbers[index+1], numbers[index]
}

func main() {
	numbers := make([]int, 0, 10)

	// Ask the user to input 10 integers
	ScanIntegers(&numbers)

	fmt.Println("Before sort:", numbers)

	// Let's sort this slice
	BubbleSort(numbers)

	// Print the slice AFTER sorting
	fmt.Println("After sort:", numbers)
}

/**
 * Reads input numbers in a single line (ex: "45 -6 37 16 78 24 99 -3 13 42")
 */
func ScanIntegers(numbers *[]int) {

	//var s_input string
	fmt.Println("Type a sequence of integers, example: 45 -6 37 16 78 24 99 -3 13 42")
	fmt.Print("Sequence: ")

	reader := bufio.NewReader(os.Stdin)
	var s_input, _ = reader.ReadString('\n')
	s_input = strings.TrimSpace(s_input)

	// break the input into multiple fields
	fields := strings.Fields(s_input)

	// Restrict to max 10 fields (integers)
	if len(fields) > 10 {
		fields = fields[:10]
	}

	for _, field := range fields {
		nb, err := strconv.Atoi(field)
		if err != nil {
			fmt.Println("! Error: Incorrect number")
			continue
		}
		// add to slice
		*numbers = append(*numbers, nb)
	}
}
