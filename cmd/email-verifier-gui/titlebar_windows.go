package main

import (
	"os"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	windowClass  = "wailsWindow"
	wmNCActivate = 0x0086
)

var (
	user32       = windows.NewLazySystemDLL("user32.dll")
	findWindowEx = user32.NewProc("FindWindowExW")
	postMessage  = user32.NewProc("PostMessageW")
)

// repaintTitleBar makes Windows draw the title bar in the current theme. Windows 10
// otherwise keeps the old color until the window gains or loses focus, so this
// switches the bar's focus look off and on. Focus itself does not move.
func repaintTitleBar() {
	window := ownWindow()
	if window == 0 {
		return
	}
	isFocused := windows.GetForegroundWindow() == window
	// Posted, not sent: these must arrive after the theme change, which Wails also posts.
	postMessage.Call(uintptr(window), wmNCActivate, boolParam(!isFocused), 0)
	postMessage.Call(uintptr(window), wmNCActivate, boolParam(isFocused), 0)
}

// ownWindow finds this program's window. Another Wails app may use the same class name.
func ownWindow() windows.HWND {
	class, err := windows.UTF16PtrFromString(windowClass)
	if err != nil {
		return 0
	}
	var window uintptr
	for {
		window, _, _ = findWindowEx.Call(0, window, uintptr(unsafe.Pointer(class)), 0)
		if window == 0 {
			return 0
		}
		var process uint32
		windows.GetWindowThreadProcessId(windows.HWND(window), &process)
		if process == uint32(os.Getpid()) {
			return windows.HWND(window)
		}
	}
}

func boolParam(value bool) uintptr {
	if value {
		return 1
	}
	return 0
}
