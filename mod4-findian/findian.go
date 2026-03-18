package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

/**
 * Reads terminal input, includes spaces.
 */
func readInput() string {
	reader := bufio.NewReader(os.Stdin)
	var str, _ = reader.ReadString('\n')
	return strings.TrimSpace(str)
}

/**
 * checks if the input string matches 'i*a*n' (no regex)
 */
func FindIan(s_input string) bool {

	// minimal length is 3 for 'ian'; if not then don't bother checking the string
	len := len(s_input)
	if len < 3 {
		return false
	}

	// check if the string starts with 'i' and ends with 'n'
	var str = strings.ToLower(s_input)
	if str[0] != 'i' || str[len-1] != 'n' {
		return false
	}

	// now check the middle to find at least one letter 'a'
	contains := false
	for i := 1; i < len-1; i++ {
		if str[i] == 'a' {
			contains = true
		}
	}

	return contains
}

func main() {
	fmt.Printf("Enter something: ")

	var input = readInput()
	var found = FindIan(input)

	if found {
		fmt.Println("Found!")
	} else {
		fmt.Println("Not found!")
	}
}
