package main
import "fmt"

func museList() {
	muse := []string{"Florynn", "Hina", "deaXdelta", "anntonet"}

	for i:=0; i < len(muse); i++ {
		fmt.Println(muse[i])
	}
}

func seyHello(name string) {
	fmt.Println("Hello", name)
}

//return function
func setAge(age int) int {
	return age
}

func setName(name string) (txt string) {
	txt = name
	return
}

func setData(id int, name string, age int) (idx int, uname string, uage int){
	idx = id
	uname = name
	uage = age
	return
}

//recursion
func loop(idx int, stop int) int {
	if idx == stop+1 {
		return 0
	}
	fmt.Println(idx)
	return loop(idx+1, stop)
}

func main() {
	museList()
	seyHello("Warakorn")

	age := setAge(20)
	name := setName("Warakorn")
	fmt.Println(name)
	fmt.Println(age)

	fmt.Println("My data")
	id, name, age := setData(1, "Yuki", 20)
	fmt.Print(id," ",name," ",age, "\n")

	fmt.Println("LOOP")
	loop(1, 10)
}