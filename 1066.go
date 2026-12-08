package main

import (
	"fmt"
)
 
func main() {

 var num, par, impar, pos, neg int 

for i := 1; i <= 5; i++ {
    
    fmt.Print("")
    fmt.Scan(&num)

    if num % 2 == 0 {
        par++
    } else {
        impar++
    }

    if num > 0 && num != 0 {
        pos++
    } else if  num < 0 && num != 0 {
        neg++
    }
}

    fmt.Printf("%v valor(es) par(es)\n%v valor(es) impar(es)\n%v valor(es) positivo(s)\n%v valor(es) negativo(s)\n", par, impar, pos, neg)
}
