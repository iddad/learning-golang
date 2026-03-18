package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Animal interface {
	Eat()
	Move()
	Speak()
}

type Cow struct{}
type Bird struct{}
type Snake struct{}

func (c Cow) Eat()   { fmt.Println("grass") }
func (c Cow) Move()  { fmt.Println("walk") }
func (c Cow) Speak() { fmt.Println("moo") }

func (c Bird) Eat()   { fmt.Println("worms") }
func (c Bird) Move()  { fmt.Println("fly") }
func (c Bird) Speak() { fmt.Println("peep") }

func (c Snake) Eat()   { fmt.Println("mice") }
func (c Snake) Move()  { fmt.Println("slither") }
func (c Snake) Speak() { fmt.Println("hsss") }

var animals = map[string]Animal{}

func main() {

	fmt.Println("Create an animal (cow, bird, snake) then ask a question (eat, move, speak)")
	fmt.Println("Synthax is either:")
	fmt.Println("> newanimal <name> <kind>")
	fmt.Println("> query <name> <behavior>")
	fmt.Println("Example: newanimal bobby cow")
	fmt.Println("Example: query bobby eat")
	fmt.Println("Your turn:")
	fmt.Println("----------")

	reader := bufio.NewReader(os.Stdin)
	// Infinite loop OMG
	for true {
		QueryUserInput(reader)
	}
}

/**
 * Read the user questions such as: "newanimal john bird" / "query john speak" / etc..
 */
func QueryUserInput(reader *bufio.Reader) {

	fmt.Print("> ")

	var s_input, _ = reader.ReadString('\n')
	s_input = strings.TrimSpace(s_input)

	// break the input into multiple fields
	fields := strings.Fields(s_input)

	// check valid number of fields, should be 2 (ex: "cow eat")
	if len(fields) != 3 {
		fmt.Println("Incorrect input, please try again")
		return
	}

	switch fields[0] {
	case "newanimal":
		// create a new animal
		createNewAnimal(fields[1], fields[2])
	case "query":
		queryExistingAnimal(fields[1], fields[2])
	default:
		fmt.Println("Error: unknown command:", fields[0])
	}
}

func createNewAnimal(name string, kind string) {
	switch kind {
	case "cow":
		animals[name] = Cow{}
	case "bird":
		animals[name] = Bird{}
	case "snake":
		animals[name] = Snake{}
	default:
		fmt.Printf("Error: unknown type of animal '%s'\n", kind)
		return
	}
	fmt.Println("Created it!")
}

func queryExistingAnimal(name string, behavior string) {
	// get existing animal
	animal, ok := animals[name]
	if ok {
		// process behavior
		switch behavior {
		case "eat":
			animal.Eat()
		case "move":
			animal.Move()
		case "speak":
			animal.Speak()
		default:
			fmt.Printf("Error: unknown behavior '%s'\n", behavior)
		}
	} else {
		fmt.Printf("Error: unknown animal '%s'\n", name)
	}
}
