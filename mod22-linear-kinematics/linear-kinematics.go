package main

import (
	"fmt"
	"strconv"
	"strings"
)

/**
 * Read a float64 from user input
 */
func ScanFloat(label string) float64 {
	var s_input string
	fmt.Print(label)
	fmt.Scanf("%s", &s_input)

	s_clean := strings.TrimSpace(s_input)
	f64, _ := strconv.ParseFloat(s_clean, 64)
	return f64
}

/**
 * s - displacement of the object
 * t - time for which the object moved
 * a - acceleration of the object
 * v0 - initial velocity of the object
 * s0 - initial displacement of the object
 */
func main() {

	fmt.Println("Enter values for acceleration, initial velocity, initial displacement, and time")
	a := ScanFloat("Acceleration (m/s): ")
	v0 := ScanFloat("Initial velocity (m/s): ")
	s0 := ScanFloat("Initial displacement (m): ")

	t := ScanFloat("Time (s): ")
	fmt.Printf("Values: [a=%.2f] [v0=%.2f] [d0=%.2f] [t=%.2f]\n", a, v0, s0, t)

	displace := GenDisplaceFn(a, v0, s0)
	s := displace(t)
	fmt.Printf("s = %f m\n", s)

	// ask for second time
	t = ScanFloat("Time (s): ")
	s = displace(t)
	fmt.Printf("s = %f m\n", s)
}

func GenDisplaceFn(a float64, v0 float64, s0 float64) func(float64) float64 {
	return func(t float64) float64 {
		return (1./2)*a*t*t + v0*t + s0
	}
}
