package persistence

import (
	"BlackoutC2Lite/Modules/persistence/linux"
	"BlackoutC2Lite/Modules/persistence/windows"
	"fmt"

	"runtime"
)

func Whatoswithpersistence() {
    if runtime.GOOS == "windows" {
		persistence.GoHKCUU()
    } else if runtime.GOOS == "linux" {
		linux.Gnupersistence()
	} else {
		fmt.Print("oh.... mac?")
	}
}