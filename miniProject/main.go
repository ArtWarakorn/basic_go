//This project is call miniBank

package main
import "fmt"


var account_id int = 1000
var users_name string
var password string
var balans float32 = 0


//create account
func createAccount(username string, pass string) bool {

	users_name = username
	password = pass
	
	if account_id == 0 || users_name == "" || password == "" {
		return false
	}

	account_id++
	return true
}

//sign in
func login(user string, pass string) bool {
	if user == users_name && pass == password {
		return true
	}
	return false
}

//this function for deposit
func deposit(id int, bal float32) {

	if id == account_id && bal >= 0 {
		fmt.Println("deposit successfull!")
		balans += bal
		fmt.Println("now balanc :", balans)
	} else {
		fmt.Println("account id not true")
	}
}
//this function for withdraw
func withdraw(id int, bal float32) {
	if id == account_id && bal > 0 &&  balans > 0 {
		fmt.Println("withdraw successfull!")
		balans -= bal
		fmt.Println("now balanc :", balans)
	} else if balans <= 0 {
		fmt.Println("your not have money")
	} else {
		fmt.Println("account id not true")
	}
}

func getBalans() float32 {
	return balans
}

func main() {

	acc1 := createAccount("yuki", "yuki123")
	if acc1 == true {

		fmt.Println("create account sucessfull!")
		fmt.Println("Hello", users_name)

		signin := login("yuki", "yuki1234")

		if signin == true {
			fmt.Println("sign in sucessfull!")
			deposit(1001, 2000)
			deposit(1001, 1000)
			withdraw(1001, 3000)
			withdraw(1001, 20)

			fmt.Println(getBalans())
		} else {
			fmt.Println("log in failed")
		}

	} else {
		fmt.Println("Please input account_id or usersname or password")
	}
	
}