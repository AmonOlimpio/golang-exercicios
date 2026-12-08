package main

import "fmt"

func main(){
	var N, resto int

	fmt.Print("Digite o tempo: ")
	fmt.Scan(&N)

	horas := N / 3600 
	resto = N % 3600

	minutos := resto / 60
	segundos := resto % 60

	fmt.Printf("%d:%d:%d\n", horas, minutos, segundos)

}