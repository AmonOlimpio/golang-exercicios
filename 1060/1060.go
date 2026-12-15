package main

import (
	"fmt"
)
 
func main() {

    var num float64
	var cont int

	for i := 1; i <= 6; i++{
		fmt.Print("")
		fmt.Scan(&num)

		if num != 0{
			if num > 0{
				cont++		
			}
		}
	}

	fmt.Printf("%v valores positivos\n", cont)
}
