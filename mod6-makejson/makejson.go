package main

import (
	"bufio"
	"encoding/json"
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

func main() {

	fmt.Printf("Name: ")
	var name = readInput()
	fmt.Printf("Address: ")
	var addr = readInput()

	// Map
	contact := map[string]string{"name": name, "address": addr}
	// Marshall to JSON
	jstr, err := json.Marshal(contact)
	if err != nil {
		fmt.Println("Error when converting to JSON.")
	}

	// print json
	fmt.Println("JSON:", string(jstr))
}
