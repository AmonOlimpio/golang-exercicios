package main
 
import (
    "fmt"
)
 
func main() {

var N int 

fmt.Print("")
fmt.Scan(&N)

if N > 2 && N < 1000{
		for i := 1; i <= 10; i++ {
			fmt.Printf("%v x %v = %v\n", i, N, i*N)
		}
	}
}
