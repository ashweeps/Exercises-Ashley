package main

import "fmt"

func calcularMaximo(numeros []int, canal chan int) {
	mayor := numeros[0]

	for _, numero := range numeros {
		if numero > mayor {
			mayor = numero
		}
	}

	canal <- mayor
}

func calcularProducto(numeros []int, canal chan int) {
	res := 1

	for _, numero := range numeros {
		res = res * numero
	}

	canal <- res
}

func contarPares(numeros []int, canal chan int) {
	pares := 0

	for _, numero := range numeros {
		if numero%2 == 0 {
			pares = pares + 1
		}
	}

	canal <- pares
}

func main() {

	var cantidad int
	var numero int
	numeros := []int{}

	fmt.Println("Cuantos numeros desea ingresar?")
	fmt.Scan(&cantidad)

	if cantidad <= 0 {
		fmt.Println("Cantidad incorrecta")
		return
	}

	for i := 0; i < cantidad; i++ {
		fmt.Println("Ingrese un numero:")
		fmt.Scan(&numero)
		numeros = append(numeros, numero)
	}

	canal1 := make(chan int)
	canal2 := make(chan int)
	canal3 := make(chan int)

	go calcularMaximo(numeros, canal1)
	go calcularProducto(numeros, canal2)
	go contarPares(numeros, canal3)

	maximo := <-canal1
	producto := <-canal2
	pares := <-canal3

	fmt.Println("Lista de numeros:", numeros)
	fmt.Println("El numero mayor es:", maximo)
	fmt.Println("El producto es:", producto)
	fmt.Println("La cantidad de numeros pares es:", pares)
}
