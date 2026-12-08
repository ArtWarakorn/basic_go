package main
import "fmt"

type Users struct {
	id int
	name string
	age int
}


func main() {
	var user1 Users
	var user2 Users

	user1.id = 1
	user1.name = "Yuki"
	user1.age = 20

	user2.id = 2
	user2.name = "deaX"
	user2.age = 28

	fmt.Println(user1)
	fmt.Println(user2)

	fmt.Println(user1.age)
}