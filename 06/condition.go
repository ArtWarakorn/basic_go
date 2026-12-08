package main
import "fmt"

func main() {
	//if..else
	var x int = -2
	if x > 2 {
		fmt.Println(x, " gt 2")
	} else if x == 2 {
		fmt.Println(x, "eql 2")
	} else {
		fmt.Println(x, "lt 2")
		if x == -2 {
			fmt.Println(x, "eql -2")
		}
	}
}