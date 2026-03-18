package main

import (
	"fmt"
	"strconv"
	"strings"
)

func ScanFloat() {
	fmt.Printf("Enter float: ")
	var s_input string
	fmt.Scanf("%s", &s_input)

	s_clean := strings.TrimSpace(s_input)
	f_input, _ := strconv.ParseFloat(s_clean, 64)
	i_input := int(f_input)
	fmt.Printf("Float value (long)    = %f\n", f_input)
	fmt.Printf("Float value (shorter) = %.2f\n", f_input)
	fmt.Printf("Integer value (trunc) = %d\n", i_input)
}

func main() {
	ScanFloat()
}
