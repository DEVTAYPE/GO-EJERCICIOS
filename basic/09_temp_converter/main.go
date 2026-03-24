package main

import "fmt"

func celsiusToFahrenheit(c float64) float64 {
	return (c * 9 / 5) + 32
}

func fahrenheitToCelsius(f float64) float64 {
	return (f - 32) * 5 / 9
}

func main() {
	var opcion int
	fmt.Println("Conversor de temperaturas:")
	fmt.Println("1. Celsius → Fahrenheit")
	fmt.Println("2. Fahrenheit → Celsius")
	fmt.Print("Opción: ")
	fmt.Scanln(&opcion)

	switch opcion {
	case 1:
		var c float64
		fmt.Print("Ingrese grados Celsius: ")
		fmt.Scanln(&c)
		fmt.Printf("%.2f °C = %.2f °F\n", c, celsiusToFahrenheit(c))
	case 2:
		var f float64
		fmt.Print("Ingrese grados Fahrenheit: ")
		fmt.Scanln(&f)
		fmt.Printf("%.2f °F = %.2f °C\n", f, fahrenheitToCelsius(f))
	default:
		fmt.Println("Opción inválida")
	}
}
