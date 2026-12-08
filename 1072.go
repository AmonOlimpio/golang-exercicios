package main

import (
	"fmt"
)
 
func main() {

   var N, X, contIn, contOut int

	fmt.Print("")
	fmt.Scan(&N)

   if N < 10000 {
	for i := 1; i <= N; i++{
		fmt.Print("")
		fmt.Scan(&X)

		if X >= 10 && X <= 20{
			contIn++
		} else {
			contOut++
		}
	}
	fmt.Printf("%v in\n%v out\n", contIn, contOut)
}

}
