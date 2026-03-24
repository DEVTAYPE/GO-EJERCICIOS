package main

import (
	"fmt"
)

func maxOfThree(a, b, c int) int {
	m := a
	if b > m {
		m = b
	}
	if c > m {
		m = c
	}
	return m
}

func main() {
	a, b, c := 1, 4, 6
	fmt.Printf("Entre %d, %d y %d el mayor es %d\n", a, b, c, maxOfThree(a, b, c))

	numbers := []int{1, 2, 4, 23, 5, 6, 7}
	currentMax := numbers[0]
	for _, n := range numbers {
		if n > currentMax {
			currentMax = n
		}
	}
	fmt.Printf("El numero %d es mayor en la lista %v\n", currentMax, numbers)
}
