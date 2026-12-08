package main
 
import (
    "fmt"
)
 
func main() {

	var codigo, qtde int
	cardapio  := make(map[int]float64)

	cardapio[1] = 4.00
	cardapio[2] = 4.50
	cardapio[3] = 5.00
	cardapio[4] = 2.00
	cardapio[5] = 1.50


	fmt.Print("")
	fmt.Scan(&codigo)

	fmt.Print("")
	fmt.Scan(&qtde)

	fmt.Printf("Total: R$ %.2f\n", float64(cardapio[codigo] * float64(qtde)))
}
