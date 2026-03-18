package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

/**
 * Reads input using Scanf for convenience.
 * Could use `bufio` to secure input but that's not the point of this assignment.
 */
func ScanIntegers() {
	var sli = make([]int, 0, 3)
	var s_input string
	fmt.Println("Usage: type an integer, or 'X' to quit")
	for s_input != "x" {
		fmt.Printf("Int: ")
		fmt.Scan(&s_input)
		// clean input string
		s_clean := strings.ToLower(strings.TrimSpace(s_input))

		// quit loop if 'x' is entered
		if s_clean == "x" {
			break
		}

		// convert to INT
		nb, _ := strconv.Atoi(s_clean)

		// add to slice
		sli = append(sli, nb)

		// sort slice & print it
		slices.Sort(sli)
		fmt.Println("Sorted slice: ", sli)
	}
}

func main() {
	ScanIntegers()

	// show that we're quitting properly
	fmt.Println("Quitting...")
}
