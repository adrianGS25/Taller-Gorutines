package main

import "fmt"

func maximo(nums []int, c chan int) {
	max := nums[0]
	for _, v := range nums {
		if v > max {
			max = v
		}
	}
	c <- max
}

func producto(nums []int, c chan int) {
	prod := 1
	for _, v := range nums {
		prod *= v
	}
	c <- prod
}

func contarPares(nums []int, c chan int) {
	pares := 0
	for _, v := range nums {
		if v%2 == 0 {
			pares++
		}
	}
	c <- pares
}

func main() {
	var n int
	fmt.Print("¿Cuántos números? ")
	fmt.Scan(&n)

	if n <= 0 {
		fmt.Println("La cantidad debe ser mayor que 0")
		return
	}

	nums := make([]int, n)
	for i := 0; i < n; i++ {
		fmt.Printf("Número %d: ", i+1)
		fmt.Scan(&nums[i])
	}

	// Un canal para cada resultado
	cMax := make(chan int)
	cProd := make(chan int)
	cPares := make(chan int)

	// Las tres operaciones corren concurrentemente
	go maximo(nums, cMax)
	go producto(nums, cProd)
	go contarPares(nums, cPares)

	// main espera cada resultado
	fmt.Println("Máximo:", <-cMax)
	fmt.Println("Producto:", <-cProd)
	fmt.Println("Cantidad de pares:", <-cPares)
}