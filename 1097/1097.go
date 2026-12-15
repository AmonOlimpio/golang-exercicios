
package main

import "fmt"

func main() {
    k := 7

    for i := 1; i <= 9; i += 2 {
        for x, j := 1, k; x <= 3; x, j = x+1, j-1 {
            fmt.Printf("I=%v J=%v\n", i, j)
        }
        k += 2
    }
}
