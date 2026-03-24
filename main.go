// EJERCICIO 1:
// imprima "Hola, mundo" y otro que reciba el nombre del usuario por entrada y lo salude.

// package main

// import (
// 	"bufio"
// 	"fmt"
// 	"os"
// 	"strings"
// )

// func main() {
// 	// Imprimir hola mundo
// 	fmt.Println("Hola, mundo")

// 	// Obtener nombre por entrada y saludar Metodo 1
// 	var name string

// 	fmt.Print("Ingrese su nombre: ")
// 	_, err := fmt.Scanln(&name)

// 	if err != nil {
// 		fmt.Println("Error al obtener nombre.")
// 	}

// 	fmt.Printf("Hola estimado %s\n", name)

// 	// Metodo 2
// 	reader := bufio.NewReader(os.Stdin)

// 	fmt.Print("Ingrese su nombre: ")
// 	name, err = reader.ReadString('\n')

// 	if err != nil {
// 		fmt.Println("Error al obtener nombre.")
// 	}

// 	// Limpiar espacios al a los extremos y saltos de linea
// 	name = strings.TrimSpace(name)
// 	fmt.Printf("Hola estimado %s\n", name)
// }

// EJERCICIO 2
// Sumar dos números
// Un programa que pida dos números y muestre su suma, usando variables y entradas básicas
// package main

// import (
// 	"bufio"
// 	"fmt"
// 	"os"
// 	"strconv"
// 	"strings"
// )

// func leerNum(reader *bufio.Reader, msg string) (int, error) {

// 	fmt.Print(msg)
// 	numString, err := reader.ReadString('\n')
// 	if err != nil {
// 		return 0, fmt.Errorf("Error al momento de obtener el numero")
// 	}

// 	numString = strings.TrimSpace(numString)
// 	num1, err := strconv.Atoi(numString)

// 	if err != nil {
// 		return 0, fmt.Errorf("El num ingresado es invalido")
// 	}

// 	return num1, nil

// }

// func main() {

// 	reader := bufio.NewReader(os.Stdin)

// 	num1, err := leerNum(reader, "Ingrese el num 1: ")
// 	if err != nil {
// 		fmt.Printf("Num 1 %s: \n", err)
// 		return
// 	}

// 	num2, err := leerNum(reader, "Ingrese el num 2: ")
// 	if err != nil {
// 		fmt.Printf("Num 2 %s: \n", err)
// 		return
// 	}

// 	// Sumar
// 	sum := num1 + num2
// 	fmt.Printf("La suma de los numero %d y %d es %d", num1, num2, sum)

// }

// EJERCICIO 3
// Mayor de tres números
// Dados tres números, devuelve el mayor (usa if/elif/else o operadores ternarios).
// package main

// import (
// 	"fmt"
// 	"strconv"
// 	"strings"
// )

// func main() {
// 	num1, num2, num3 := 1, 4, 6

// 	if num1 > num2 && num1 > num3 {
// 		fmt.Printf("El num %d es mayor que %d y %d.", num1, num2, num3)
// 		return
// 	}

// 	if num2 > num3 && num2 > num1 {
// 		fmt.Printf("El num %d es mayor que %d y %d.", num2, num1, num3)
// 		return
// 	}

// 	fmt.Printf("El num %d es mayor que %d y %d.", num3, num1, num2)

// 	// OTRA FORMA
// 	numbers := []int{1, 2, 4, 23, 5, 6, 7}

// 	currentNumMayor := numbers[0]

// 	for _, num := range numbers {
// 		if num > currentNumMayor {
// 			currentNumMayor = num
// 		}
// 	}

// 	otros := []string{}
// 	for _, num := range numbers {
// 		if num != currentNumMayor {
// 			otros = append(otros, strconv.Itoa(num))
// 		}
// 	}

// 	text := fmt.Sprintf("El numero %d es mayor que los numeros: %s.", currentNumMayor, strings.Join(otros, ", "))

// 	// text := "El numero " + strconv.Itoa(currentNumMayor) + " es mayor que los numero: "

// 	// for _, num := range numbers {
// 	// 	if num != currentNumMayor {
// 	// 		text += strconv.Itoa(num) + ", "
// 	// 	}
// 	// }

// 	fmt.Println(text)

// }

// EJERCICIO 4
// Factorial de un número
// Calcula el factorial de un entero positivo usando bucle y luego usando recursión.

// package main

// import "fmt"

// func recursion(num int) int {

// 	if num == 1 || num == 0 {
// 		return 1
// 	}

// 	return num * recursion(num-1)
// }

// func main() {

// 	numberFac := 4

// 	if numberFac <= 1 {
// 		fmt.Printf("La factorial de %d es: 1", numberFac)
// 	}

// 	mul := 1

// 	for num := range numberFac + 1 {
// 		if num != 0 {
// 			mul = mul * num
// 		}
// 	}

// 	fmt.Printf("La factorial de %d es: %d \n", numberFac, mul)
// 	fmt.Printf("La factorial de %d es: %d", numberFac, recursion(numberFac))
// }

// EJERCICIO 5
// Invertir una cadena
// Dado un string, devuelve el mismo en orden inverso (sin reverse si tu lenguaje lo trae).
// package main

// import (
// 	"fmt"
// )

// func revertText(arr []rune, lenArr int) string {

// 	if lenArr == 0 {
// 		return ""
// 	}

// 	return string(arr[lenArr-1]) + revertText(arr, lenArr-1)
// }

// func main() {
// 	myText := "Hello my friend"
// 	// textoToArray := strings.Split(myText, "")
// 	textoToArray := []rune(myText)

// 	fmt.Println(revertText(textoToArray, len(textoToArray)))
// }

// EJERCICIO 6
// Contar vocales en un texto
// Ingresa un texto y cuenta cuántas vocales (a, e, i, o, u) tiene
// package main

// import (
// 	"fmt"
// 	"strings"
// )

// func includeString(slice []string, text string) bool {
// 	for _, v := range slice {
// 		if v == text {
// 			return true
// 		}
// 	}

// 	return false
// }

// func main() {
// 	text := "abcdaewAOiiII"
// 	totalCount := 0

// 	for idx := range text {
// 		char := strings.ToLower(string(text[idx]))

// 		// if includeString([]string{"a", "e", "i", "o", "u"}, char) {
// 		// 	totalCount += 1
// 		// }

// 		if strings.Contains("aeiou", char) {
// 			totalCount += 1
// 		}

// 	}

// 	fmt.Printf("El total de vocales es: %d", totalCount)
// }

// package main

// EJERCICIO TABLA MULTIPLICAR
// package main

// import "fmt"

// func main() {
// 	var num int
// 	fmt.Print("Ingrese un número: ")
// 	fmt.Scanln(&num)

// 	fmt.Printf("Tabla de multiplicar del %d:\n", num)
// 	for i := 1; i <= 10; i++ {
// 		fmt.Printf("%d x %d = %d\n", num, i, num*i)
// 	}
// }

// Ejercicio areas
// package main

// import (
// 	"fmt"
// 	"math"
// )

// func main() {
// 	var opcion int
// 	fmt.Println("Seleccione la figura:")
// 	fmt.Println("1. Círculo")
// 	fmt.Println("2. Rectángulo")
// 	fmt.Println("3. Triángulo")
// 	fmt.Print("Opción: ")
// 	fmt.Scanln(&opcion)

// 	switch opcion {
// 	case 1:
// 		var radio float64
// 		fmt.Print("Ingrese el radio: ")
// 		fmt.Scanln(&radio)
// 		area := math.Pi * math.Pow(radio, 2)
// 		fmt.Printf("Área del círculo: %.2f\n", area)

// 	case 2:
// 		var base, altura float64
// 		fmt.Print("Ingrese la base: ")
// 		fmt.Scanln(&base)
// 		fmt.Print("Ingrese la altura: ")
// 		fmt.Scanln(&altura)
// 		area := base * altura
// 		fmt.Printf("Área del rectángulo: %.2f\n", area)

// 	case 3:
// 		var base, altura float64
// 		fmt.Print("Ingrese la base: ")
// 		fmt.Scanln(&base)
// 		fmt.Print("Ingrese la altura: ")
// 		fmt.Scanln(&altura)
// 		area := (base * altura) / 2
// 		fmt.Printf("Área del triángulo: %.2f\n", area)

// 	default:
// 		fmt.Println("Opción inválida")
// 	}
// }

// package main

// import "fmt"

// func celsiusToFahrenheit(c float64) float64 {
// 	return (c * 9 / 5) + 32
// }

// func fahrenheitToCelsius(f float64) float64 {
// 	return (f - 32) * 5 / 9
// }

// func main() {
// 	var opcion int
// 	fmt.Println("Conversor de temperaturas:")
// 	fmt.Println("1. Celsius → Fahrenheit")
// 	fmt.Println("2. Fahrenheit → Celsius")
// 	fmt.Print("Opción: ")
// 	fmt.Scanln(&opcion)

// 	switch opcion {
// 	case 1:
// 		var c float64
// 		fmt.Print("Ingrese grados Celsius: ")
// 		fmt.Scanln(&c)
// 		fmt.Printf("%.2f °C = %.2f °F\n", c, celsiusToFahrenheit(c))

// 	case 2:
// 		var f float64
// 		fmt.Print("Ingrese grados Fahrenheit: ")
// 		fmt.Scanln(&f)
// 		fmt.Printf("%.2f °F = %.2f °C\n", f, fahrenheitToCelsius(f))

// 	default:
// 		fmt.Println("Opción inválida")
// 	}
// }

// Lista de tareas pendientes (CLI)
// Una mini‑lista de tareas en memoria: añadir, listar y marcar como completada (sin base de datos)

package main

import "fmt"

func main() {
	fmt.Println("Esta carpeta contiene ejercicios básicos de Go.")
	fmt.Println("Revisa el README para instrucciones: README.md")
}
