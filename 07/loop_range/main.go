package main
import "fmt"

func main() {
	//slice
	muse := []string{"Florynn", "Hina", "deaXdelta", "anntonet"}

	//loop range
	for idx, val := range muse {
		fmt.Print(idx, " ", val, "\n")
	}

	//loop range just get index
	for idx, _ := range muse {
		fmt.Println(idx)
	}

	//loop range just get value
	for _, val := range muse {
		fmt.Println(val)
	}
}