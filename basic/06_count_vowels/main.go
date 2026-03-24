package main

import (
	"fmt"
	"strings"
)

func countVowels(s string) int {
	s = strings.ToLower(s)
	count := 0
	for _, r := range s {
		switch r {
		case 'a', 'e', 'i', 'o', 'u':
			count++
		}
	}
	return count
}

func main() {
	text := "abcdaewAOiiII"
	fmt.Printf("Texto: %s\n", text)
	fmt.Printf("Total de vocales: %d\n", countVowels(text))
}
