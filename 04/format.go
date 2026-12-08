package main
import "fmt"

func main() {
	var i = 15.5
	var txt = "Hello world"

	fmt.Printf("%v\n", i)		//print defult variable
	fmt.Printf("%#v\n", txt)	//print go syntax format
	fmt.Printf("%v%%\n", i)		//print % sign
	fmt.Printf("%T\n", txt)		//print data type
}