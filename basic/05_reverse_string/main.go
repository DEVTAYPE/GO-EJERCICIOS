package main

import (
	"fmt"
)

func reverse(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

func main() {
	txt := "Hello my friend"
	fmt.Printf("Texto original: %s\n", txt)
	fmt.Printf("Texto invertido: %s\n", reverse(txt))
}
