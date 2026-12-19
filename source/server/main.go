package src

import (
	"fmt"
	"BlackoutServer/TCP"
)

func main() {
	fmt.Println("welcome de blackout c2 lite server . made by hackpatato")
	tcp.Server()
	fmt.Println("if you want send a message to client ( if you have one? press 1)")
	var userwants string
	fmt.Scan(&userwants)
	if userwants == "1" {
		tcp.SendAmessage()
	} else {
		fmt.Println("you write : ", userwants)
	}
	
}