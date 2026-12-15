package main

import (
	"fmt"
)
 
func main() {

	for i := 1; i <= 9; i += 2{
		for x, j := 1, 7; x <= 3 && j != 4; x, j = x+1, j-1{
			fmt.Printf("I=%v J=%v\n", i, j)
		}
	} 
} 
