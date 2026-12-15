package main
 
import (
    "fmt"
)
 
func main() {

    var num, cont int

	for i := 1; i <= 5; i++{

		fmt.Print("")
		fmt.Scan(&num)

		if num % 2 == 0{
			cont++
		} 
	}

	fmt.Printf("%v\n", cont)
}
