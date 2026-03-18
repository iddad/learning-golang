package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Animal struct {
	food       string
	locomotion string
	noise      string
}

func (a Animal) Eat() {
	fmt.Println(a.food)
}

func (a Animal) Move() {
	fmt.Println(a.locomotion)
}

func (a Animal) Speak() {
	fmt.Println(a.noise)
}

// Initialise three animals (private constants)
var cow = Animal{food: "grass", locomotion: "walk", noise: "moo"}
var bird = Animal{food: "worms", locomotion: "fly", noise: "peep"}
var snake = Animal{food: "mice", locomotion: "slither", noise: "hsss"}

var animalsMap = map[string]Animal{"cow": cow, "bird": bird, "snake": snake}

func main() {

	fmt.Println("Type an animal (cow, bird, snake) and a question (eat, move, speak)")
	fmt.Println("Example: cow eat")
	fmt.Println("Your turn:")
	fmt.Println("----------")

	reader := bufio.NewReader(os.Stdin)
	// Infinite loop OMG
	for true {
		AskUserInput(reader)
	}
}

/**
 * Read the user questions such as: "cow eat" / "bird move" / etc..
 */
func AskUserInput(reader *bufio.Reader) {

	fmt.Print("> ")

	var s_input, _ = reader.ReadString('\n')
	s_input = strings.TrimSpace(s_input)

	// break the input into multiple fields
	fields := strings.Fields(s_input)

	// check valid number of fields, should be 2 (ex: "cow eat")
	if len(fields) != 2 {
		fmt.Println("Incorrect input, please try again")
		return
	}

	animal, ok := animalsMap[fields[0]]
	if !ok {
		fmt.Println("Error: unknown animal", fields[0])
		return
	}

	switch fields[1] {
	case "eat":
		animal.Eat()
	case "move":
		animal.Move()
	case "speak":
		animal.Speak()
	default:
		fmt.Println("Error: unknown verb", fields[1])
	}
}
