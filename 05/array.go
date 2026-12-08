package main
import "fmt"

func main() {
	// var variable_name = [length]datatyp{0,1,2,3,...} //fix length
	// var variable_name = [...]datatyp{0,1,2,3,...} //length inferred

	var car = [4]string{"Toyota", "tesla", "lambo", "misu"}
	fmt.Println(car)
	var price = [...]int{100, 200, 300, 400, 500}
	quantity := [...]int{2, 3, 4, 5, 6, 7}

	fmt.Println(price)
	fmt.Println(quantity)
	//slice
	nullslice := [...]int{}
	fmt.Println(len(nullslice))
	fmt.Println(cap(nullslice))
	fmt.Println(len(quantity))
	fmt.Println(cap(quantity))
}