package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"sync"
)

/**
 * Sort the slice
 */
func BubbleSort(numbers []int, wg *sync.WaitGroup) {
	sliceLen := len(numbers)
	for i := 0; i < sliceLen; i++ {
		for j := 0; j < sliceLen-i-1; j++ {
			if numbers[j+1] < numbers[j] {
				Swap(numbers, j)
			}
		}
	}
	wg.Done()
}

/**
 * Swap two numbers in the slice
 */
func Swap(numbers []int, index int) {
	numbers[index], numbers[index+1] = numbers[index+1], numbers[index]
}

func main() {
	numbers := []int{}
	ScanIntegers(&numbers)

	// length of the array
	length := len(numbers)
	fmt.Printf("main: %d numbers scanned\n", length)

	// length of sub arrays:
	splitLength := int(math.Floor(float64(length) / 4.))

	// start the 4 routines to bubble sort each portion
	var wg sync.WaitGroup
	for i := 0; i < 3; i++ {
		start := i * splitLength
		end := (i + 1) * splitLength
		sli := numbers[start:end]
		fmt.Printf("Sorting sli[%d:%d] values %v\n", start, end, sli)
		wg.Add(1)
		go BubbleSort(numbers[start:end], &wg)
	}
	// Last part
	start := 3 * splitLength
	sli := numbers[start:]
	fmt.Printf("Sorting sli[%d:] values %v\n", start, sli)
	wg.Add(1)
	go BubbleSort(sli, &wg)

	// Wait
	wg.Wait()
	// Final print
	fmt.Println("After sorts:", numbers)
}

/**
 * Reads input numbers in a single line (ex: "45 -6 37 16 78 24 99 -3 13 42")
 */
func ScanIntegers(numbers *[]int) {

	fmt.Println("Type a sequence of integers, example: 45 -6 37 16 78 24 99 -3 13 42")
	fmt.Print("Sequence: ")

	reader := bufio.NewReader(os.Stdin)
	var s_input, _ = reader.ReadString('\n')
	s_input = strings.TrimSpace(s_input)

	// break the input into multiple fields
	fields := strings.Fields(s_input)

	for _, field := range fields {
		nb, err := strconv.Atoi(field)
		if err != nil {
			fmt.Println("! Error: Incorrect number")
			continue
		}
		// add to slice
		*numbers = append(*numbers, nb)
	}
	if len(*numbers) > 0 {
		fmt.Printf("Successfully scanned %d integers\n", len(*numbers))
	} else {
		fmt.Println("Incorrect input")
	}
}
