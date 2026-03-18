package main

import (
	"fmt"
	"sync"
	"time"
)

type Host struct {
	eatChan chan int
}

type Philosopher struct {
	id        int
	leftFork  *sync.Mutex
	rightFork *sync.Mutex
	host      *Host
}

func (h *Host) AskPermission() {
	// send autorization to philosopher: it will block if the channel is already full
	h.eatChan <- 1
	fmt.Println("Host has given a permission")
}

func (h *Host) ReleasePermission() {
	// Unstack one form the channel
	<-h.eatChan
	fmt.Println("Host has released a permission")
}

func (p *Philosopher) Eat(wg *sync.WaitGroup) {
	defer wg.Done()

	// eat 3 times
	for range 3 {
		// Ask permission to host
		p.host.AskPermission()
		// Take left fork
		p.leftFork.Lock()
		// Take right fork
		p.rightFork.Lock()
		// Eat
		fmt.Printf("starting to eat #%d\n", p.id)
		time.Sleep(50 * time.Millisecond)
		fmt.Printf("finishing eating #%d\n", p.id)
		// Release right fork
		p.rightFork.Unlock()
		// Release left fork
		p.leftFork.Unlock()
		// Inform host finished eating
		p.host.ReleasePermission()
	}
}

func main() {

	// Create our host
	host := Host{eatChan: make(chan int, 2)}

	// Number of philosophers
	nbPhilo := 5

	// Create forksArr (= mutex in our assignment), as many as there are philosophers, so 5
	forksArr := make([]sync.Mutex, nbPhilo)

	// Create philosophers and assign left & right forks to each one of them
	philoArr := make([]Philosopher, nbPhilo)
	for i := range nbPhilo {
		idPhilo := i + 1
		idLeft := i
		idRight := (i + 1) % nbPhilo
		fmt.Printf("Creating philosopher #%d, forks: %d / %d\n", idPhilo, idLeft, idRight)
		philoArr[i] = Philosopher{
			id:        idPhilo,
			host:      &host,
			leftFork:  &forksArr[idLeft],
			rightFork: &forksArr[idRight]}
	}

	// Use sync & start goroutines
	var wg sync.WaitGroup

	for _, p := range philoArr {
		wg.Add(1)
		go p.Eat(&wg)
	}

	// Wait
	wg.Wait()
	// Final print
	fmt.Println("End of diner")
}
