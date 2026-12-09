package main

import (
	"fmt"
)
 
func main() {

	for x := 1; x  <= 3; x++{
		for i := 1; i <= 9; i += 2{
			fmt.Printf("I=%v\n", i)
		}
	}

} 
