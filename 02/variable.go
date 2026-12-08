package main
import "fmt"

func main() {
	// variable typ
	var myname string = "Warakorn"
	var age = 20
	var weight float32 = 169.99
	isLikeAnime := true

	fmt.Println(myname)
	fmt.Println(age)
	fmt.Println(weight)
	fmt.Println(isLikeAnime)

	//multi variable
	var a, b, c int = 1, 2, 3
	var x, y, z = "x", 5, false
	fmt.Println(a, b, c)
	fmt.Println(x, y, z)
}