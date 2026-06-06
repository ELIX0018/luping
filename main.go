package main

import (
	"fmt"
	"os"
	"runtime"
	"syscall"
	"unsafe"
)

const mainWindowClass = "WinRecorderMain"

// Custom messages for deferred hook processing
const (
	WM_HOOK_MOUSE    = WM_USER + 100
	WM_HOOK_KEYBOARD = WM_USER + 101
)

func init() {
	runtime.LockOSThread()
}

func main() {
	// Set up crash log by redirecting stderr
	logFile, err := os.OpenFile(getLogFilePath(), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err == nil {
		os.Stderr = logFile
		defer logFile.Close()
	}

	logMsg("程序启动")

	// Initialize UI Automation (COM must be on same thread as message loop due to LockOSThread)
	if err := initUIAutomation(); err != nil {
		logMsg("初始化UI Automation失败: " + err.Error())
	}
	defer uiaRelease()

	// Create recorder and player
	recorder = NewRecorder()
	player = NewPlayer()

	// Register main (hidden) window class
	hInst := getModuleHandle()
	className := utf16PtrFromString(mainWindowClass)

	wc := WNDCLASSEXW{
		CbSize:        uint32(unsafe.Sizeof(WNDCLASSEXW{})),
		LpfnWndProc:   syscall.NewCallback(mainWndProc),
		HInstance:     hInst,
		LpszClassName: className,
		HIcon:         loadIcon(0, IDI_APPLICATION),
	}

	registerClassEx(&wc)

	// Create hidden message window
	hwnd := createWindowEx(0, className, utf16PtrFromString("WinRecorder"),
		0, 0, 0, 0, 0, 0, 0, hInst, nil)
	mainWnd = uintptr(hwnd)

	// Create tray icon
	createTrayIcon(hwnd)

	// Show control window on startup
	showControlWindow()

	logMsg("进入消息循环")

	// Message loop
	var msg MSG
	for getMessage(&msg) > 0 {
		translateMessage(&msg)
		dispatchMessage(&msg)
	}

	removeTrayIcon()
	logMsg("程序退出")
}

func mainWndProc(hwnd syscall.Handle, msg uint32, wParam, lParam uintptr) uintptr {
	switch msg {
	case WM_TRAYICON:
		switch lParam {
		case WM_LBUTTONUP:
			showControlWindow()
		case WM_RBUTTONUP:
			showTrayMenu(hwnd)
		}
		return 0

	case WM_HOOK_MOUSE:
		handleDeferredMouseEvent(wParam, lParam)
		return 0

	case WM_HOOK_KEYBOARD:
		handleDeferredKeyboardEvent(wParam, lParam)
		return 0

	case WM_DESTROY:
		postQuitMessage(0)
		return 0
	}

	return defWindowProc(hwnd, msg, wParam, lParam)
}

// Logging helpers
func getLogFilePath() string {
	exe, _ := os.Executable()
	dir := ""
	for i := len(exe) - 1; i >= 0; i-- {
		if exe[i] == '\\' || exe[i] == '/' {
			dir = exe[:i]
			break
		}
	}
	if dir == "" {
		dir = "."
	}
	return dir + "\\winrecorder.log"
}

func logMsg(msg string) {
	f, err := os.OpenFile(getLogFilePath(), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return
	}
	defer f.Close()
	fmt.Fprintf(f, "[tick=%d] %s\n", getTickCount(), msg)
}
