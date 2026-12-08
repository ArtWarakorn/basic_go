package main
import "fmt"

func main() {
	
	var pet = map[string]string{"Dog":"Poppy", "Cat": "Oni", "Dear": "deaX"}
	//map function key:value syntax map[data type of key]data type of value
	petage := map[string]int{"Dog": 4, "Cat": 2, "Dear": 12}

	fmt.Printf("%T\n", pet)
	fmt.Printf("%#v\n", pet)

	fmt.Println(pet)
	fmt.Println(petage)

}