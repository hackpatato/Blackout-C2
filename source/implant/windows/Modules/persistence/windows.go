//go:build windows

package persistence

import (
	"os"
	"golang.org/x/sys/windows/registry"
)

const appName = "BlackCat"

const runPath = `Software\Microsoft\Windows\CurrentVersion\Run`

func EnableStartup() error {
    exePath, err := os.Executable()
    if err != nil {
        return err
    }

    key, err := registry.OpenKey(
        registry.CURRENT_USER,
        runPath,
        registry.SET_VALUE,
    )
    if err != nil {
        return err
    }
    defer key.Close()

    return key.SetStringValue(appName, `"`+exePath+`"`)
}