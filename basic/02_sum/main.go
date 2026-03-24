package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func leerNum(reader *bufio.Reader, msg string) (int, error) {
	fmt.Print(msg)
	numString, err := reader.ReadString('\n')
	if err != nil {
		return 0, err
	}
	numString = strings.TrimSpace(numString)
	num, err := strconv.Atoi(numString)
	if err != nil {
		return 0, err
	}
	return num, nil
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	num1, err := leerNum(reader, "Ingrese el num 1: ")
	if err != nil {
		fmt.Println("Entrada inválida")
		return
	}

	num2, err := leerNum(reader, "Ingrese el num 2: ")
	if err != nil {
		fmt.Println("Entrada inválida")
		return
	}

	sum := num1 + num2
	fmt.Printf("La suma de los numero %d y %d es %d\n", num1, num2, sum)
}
