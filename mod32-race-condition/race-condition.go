package main

import (
	"fmt"
	"time"
)

// counter is a resource shared between the two threads
var counter int

func increment() {
	for range 100000 {
		counter++
	}
	fmt.Println("Thread INCREMENT finished")
}

func decrement() {
	for range 100000 {
		counter--
	}
	fmt.Println("Thread DECREMENT finished")
}

/**
 * Exercice: Explain what the race condition is and how it can occur.
 *
 * Explanation:
 * A race condition occurs when two threads access a shared resource while it is currently modified by another thread (interleavings).
 * Here we create two threads:
 * - one thread that runs for a short period of time incrementing a shared counter
 * - one other thread that runs for short period of time, probably during the execution of the first one, and decrements the same counter at the same time.
 * We cannot know for sure but it is probable that the counter will be modified at the same time. Executing the program multiple times proves it.
 */

func main() {

	fmt.Println("Starting Thread: Increment")
	go increment() // start of first thread

	fmt.Println("Starting Thread: Decrement")
	go decrement() // strart of second thread, potentially in conflict with the first one since modifying the same value

	time.Sleep(1 * time.Second)
	if counter != 0 {
		fmt.Printf("Counter=%d, should be zero <<= Race condition occured\n", counter)
	} else {
		fmt.Printf("Counter=%d, all OK\n", counter)
	}
}
