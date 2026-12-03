package main

import "fmt"

func maximo(numeros []int, ch chan int) {
	mayor := numeros[0]

	for _, numero := range numeros {
		if numero > mayor {
			mayor = numero
		}
	}

	ch <- mayor
}

func producto(numeros []int, ch chan int) {
	total := 1

	for _, numero := range numeros {
		total = total * numero
	}

	ch <- total
}

func pares(numeros []int, ch chan int) {
	contador := 0

	for _, numero := range numeros {
		if numero%2 == 0 {
			contador = contador + 1
		}
	}

	ch <- contador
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

	ch1 := make(chan int)
	ch2 := make(chan int)
	ch3 := make(chan int)

	go maximo(numeros, ch1)
	go producto(numeros, ch2)
	go pares(numeros, ch3)

	fmt.Println("Lista de numeros:", numeros)
	fmt.Println("Numero mayor:", <-ch1)
	fmt.Println("Producto:", <-ch2)
	fmt.Println("Cantidad de pares:", <-ch3)
}
