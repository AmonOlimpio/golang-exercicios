package main

import (
	"fmt"
	"math"
)

func main() {
	// go possui 10 tipos de inteiros e dois floats

	fmt.Printf("1 + 1 = %v\n", 1 + 1)
	fmt.Printf("1 + 2.5 = %v\n", 1 + 2.5)
	fmt.Printf("10 / 3 = %v\n", 10/3)
	fmt.Printf("10 / 3.0 = %v\n", 10/3.0)
	fmt.Printf("10 / 3.0 = %.2f\n", 10/3.0) // fomata
	fmt.Printf("10 / 3.0 = %v\n", math.Round(10/3.0)) // arredonda 
	fmt.Printf("100 * 7.5 = %v\n", 100*7.5)
	fmt.Printf("5 modulo 3 = %v\n", 5%3) // % -> modulo
	fmt.Printf("100 * 0.75 = %T\n", 100*0.75)
	
	var x int = 10
	var y int64 = 20

	// fmt.Println(x + y) // Erro!

	fmt.Println(int64(x) + y) // Correto
}