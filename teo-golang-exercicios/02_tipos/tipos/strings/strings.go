package main

import "fmt"

func main() {
	fmt.Println("Oq você quiser")

	// com crase
fmt.Println(` Aq
pode
escrever
varias 
linhas`)

fmt.Printf("Tamanho da string = %v\n",len("Amon Olimpio"))

fmt.Println("amon"[0]) //byte que representa a sting (int8)
fmt.Println(string("amon"[0])) // retorna a posição da substring
}