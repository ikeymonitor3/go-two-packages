package main

import (
	"fmt"

	"github.com/ikeymonitor3/go-two-packages/calc"
)

func main() {
	result := calc.Factorial(5)
	fmt.Printf("Factorial(5) = %d\n", result)
}
