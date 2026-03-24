package main

import (
	"fmt"
	"math"
)

func main() {
	var opcion int
	fmt.Println("Seleccione la figura:")
	fmt.Println("1. Círculo")
	fmt.Println("2. Rectángulo")
	fmt.Println("3. Triángulo")
	fmt.Print("Opción: ")
	fmt.Scanln(&opcion)

	switch opcion {
	case 1:
		var radio float64
		fmt.Print("Ingrese el radio: ")
		fmt.Scanln(&radio)
		area := math.Pi * math.Pow(radio, 2)
		fmt.Printf("Área del círculo: %.2f\n", area)
	case 2:
		var base, altura float64
		fmt.Print("Ingrese la base: ")
		fmt.Scanln(&base)
		fmt.Print("Ingrese la altura: ")
		fmt.Scanln(&altura)
		area := base * altura
		fmt.Printf("Área del rectángulo: %.2f\n", area)
	case 3:
		var base, altura float64
		fmt.Print("Ingrese la base: ")
		fmt.Scanln(&base)
		fmt.Print("Ingrese la altura: ")
		fmt.Scanln(&altura)
		area := (base * altura) / 2
		fmt.Printf("Área del triángulo: %.2f\n", area)
	default:
		fmt.Println("Opción inválida")
	}
}
