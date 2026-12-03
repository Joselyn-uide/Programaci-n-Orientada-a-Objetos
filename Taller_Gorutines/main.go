package main

import "fmt"

func numMaximo(nums []int, ch chan int) {
	mayor := nums[0]
	for _, n := range nums {
		if n > mayor {
			mayor = n
		}
	}
	ch <- mayor
}

func producto(nums []int, ch chan int) {
	product := 1
	for _, n := range nums {
		product = product * n
	}
	ch <- product
}

func contarPares(nums []int, ch chan int) {
	pares := 0
	for _, n := range nums {
		if n%2 == 0 {
			pares++
		}
	}
	ch <- pares
}

func main() {
	numeros := []int{2, 4, 5, 8}

	chMax := make(chan int)
	chProd := make(chan int)
	chPares := make(chan int)

	go numMaximo(numeros, chMax)
	go producto(numeros, chProd)
	go contarPares(numeros, chPares)

	resMax := <-chMax
	resProd := <-chProd
	resPares := <-chPares

	fmt.Printf("Máximo: %d\n", resMax)
	fmt.Printf("Producto: %d\n", resProd)
	fmt.Printf("Cantidad de pares: %d\n", resPares)
}
