package main
 
import (
    "fmt"
)
 
func main() {

    var N int
	teste := make([]float64, 3)

	fmt.Print("")
	fmt.Scan(&N)

	for i := 1; i <= N; i++{
		fmt.Scan(&teste[0], &teste[1], &teste[2])

		media := ((teste[0]*2)+(teste[1]*3)+(teste[2]*5))/10

		fmt.Printf("%.1f\n", media)
	}

}
