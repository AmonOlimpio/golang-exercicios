package main

import (
	"fmt"
)
 
func main() {

  var N int

  fmt.Print("")
  fmt.Scan(&N)

  if N > 5 && N < 2000{
  	for i := 1; i <= N; i++{
			if i % 2 == 0{
				fmt.Printf("%v^2 = %v\n", i, i*i)
			} 
  		}
	}
}