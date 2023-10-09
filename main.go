package main

import (
	"fmt"

	auth "github.com/9maf4you/firewall/auth_backend"
)

func main() {
	u1 := auth.User{Name: "user3", Password: []byte("password")}
	u1.Add()
	fmt.Println("CORRECT")
	fmt.Println(u1.CheckPassword([]byte("password")))
	fmt.Println("WRONG")
	fmt.Println(u1.CheckPassword([]byte("password1")))

	//app := api.InitApp()
	//app.Listen(":8080")

}
