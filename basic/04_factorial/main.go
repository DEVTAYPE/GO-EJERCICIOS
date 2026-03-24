package main

import (
	"fmt"
)

func factorialIter(n int) int {
	if n <= 1 {
		return 1
	}
	res := 1
	for i := 2; i <= n; i++ {
		res *= i
	}
	return res
}

func factorialRec(n int) int {
	if n <= 1 {
		return 1
	}
	return n * factorialRec(n-1)
}

func main() {
	n := 5
	fmt.Printf("Factorial iterativo de %d es %d\n", n, factorialIter(n))
	fmt.Printf("Factorial recursivo de %d es %d\n", n, factorialRec(n))
}
