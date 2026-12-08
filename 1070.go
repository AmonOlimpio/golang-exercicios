package main
 
import (
    "fmt"
)
 
func main() {

	var X, cont int 
	
	fmt.Print("")
	fmt.Scan(&X)
	
	for cont < 6{	
		if X % 2 != 0{
			fmt.Printf("%v\n", X)
			cont++
		} 
		X++
	}
}
