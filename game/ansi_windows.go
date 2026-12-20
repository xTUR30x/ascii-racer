package game

import (
	"syscall"
	"unsafe"
)

// EnableANSI activa los códigos de color y cursor en la consola de Windows
func EnableANSI() {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	getMode := kernel32.NewProc("GetConsoleMode")
	setMode := kernel32.NewProc("SetConsoleMode")

	handle, err := syscall.GetStdHandle(syscall.STD_OUTPUT_HANDLE)
	if err != nil {
		return
	}
	var mode uint32
	if r, _, _ := getMode.Call(uintptr(handle), uintptr(unsafe.Pointer(&mode))); r == 0 {
		return
	}
	setMode.Call(uintptr(handle), uintptr(mode|0x0004)) // 0x0004 = ENABLE_VIRTUAL_TERMINAL_PROCESSING
}
