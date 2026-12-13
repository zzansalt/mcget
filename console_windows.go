//go:build windows

package main

import "syscall"

const utf8CodePage = 65001

// configureConsole switches the Windows console to UTF-8 so Korean and other
// Unicode UI text render properly in legacy cmd.exe / PowerShell hosts, and
// returns a cleanup function that restores the original code pages.
func configureConsole() func() {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	getOutCP := kernel32.NewProc("GetConsoleOutputCP")
	setOutCP := kernel32.NewProc("SetConsoleOutputCP")
	getInCP := kernel32.NewProc("GetConsoleCP")
	setInCP := kernel32.NewProc("SetConsoleCP")

	origOut, _, _ := getOutCP.Call()
	origIn, _, _ := getInCP.Call()
	if origOut != 0 && origOut != utf8CodePage {
		setOutCP.Call(utf8CodePage)
	}
	if origIn != 0 && origIn != utf8CodePage {
		setInCP.Call(utf8CodePage)
	}

	return func() {
		if origOut != 0 && origOut != utf8CodePage {
			setOutCP.Call(origOut)
		}
		if origIn != 0 && origIn != utf8CodePage {
			setInCP.Call(origIn)
		}
	}
}
