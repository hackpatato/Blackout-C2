package persistence

import (
	"BlackoutC2Lite/Modules/persistence/linux"
	"BlackoutC2Lite/Modules/persistence/windows"
	"fmt"

	"runtime"
)

func Whatoswithpersistence() {
    if runtime.GOOS == "windows" {
		windows.EnableStartup()
    } else if runtime.GOOS == "linux" {
		linux.LinuxStarup()
	} else {
		fmt.Print("oh.... mac?")
	}
}