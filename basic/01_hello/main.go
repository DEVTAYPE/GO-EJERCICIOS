package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	fmt.Println("Hola, mundo")

	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Ingrese su nombre: ")
	name, _ := reader.ReadString('\n')
	name = strings.TrimSpace(name)
	fmt.Printf("Hola estimado %s\n", name)
}
