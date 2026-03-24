package main

import "fmt"

func main() {
	var num int
	fmt.Print("Ingrese un número: ")
	_, err := fmt.Scanln(&num)
	if err != nil {
		fmt.Println("Entrada inválida")
		return
	}

	fmt.Printf("Tabla de multiplicar del %d:\n", num)
	for i := 1; i <= 10; i++ {
		fmt.Printf("%d x %d = %d\n", num, i, num*i)
	}
}
