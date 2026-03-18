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

type Contact struct {
	fname string
	lname string
}

/**
 * Limit a string to 20 chars
 */
func limit20(name string) string {
	if len(name) > 20 {
		return name[:20]
	}
	return name
}

func main() {

	// Ask the user to enter the name of a file
	fmt.Print("File to open: ")
	filename := readInput()

	// Open the file
	file, err := os.Open(filename)
	if err != nil {
		fmt.Println("Error, cannot open the given file:", filename, err)
		return
	}

	contacts := make([]Contact, 0, 10)

	// Use a scanner to read one line at a time
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()

		// use 'SplitN' to save last names containing spaces
		fields := strings.SplitN(line, " ", 2)

		// check if we have both first and last names
		if len(fields) == 2 {
			contact := Contact{fname: limit20(fields[0]), lname: limit20(fields[1])}
			contacts = append(contacts, contact)
		} else {
			fmt.Println("! line is invalid: ", line)
		}
	}

	file.Close()

	// Print the slice
	fmt.Println(contacts)

	// Iterate to print each one separately
	for _, contact := range contacts {
		fmt.Println("-", contact.fname, contact.lname)
	}
}
