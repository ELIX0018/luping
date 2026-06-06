package main

import (
	"syscall"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	ole32    = syscall.NewLazyDLL("ole32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	oleaut32 = syscall.NewLazyDLL("oleaut32.dll")

	// user32
	procRegisterClassExW     = user32.NewProc("RegisterClassExW")
	procCreateWindowExW      = user32.NewProc("CreateWindowExW")
	procDefWindowProcW       = user32.NewProc("DefWindowProcW")
	procGetMessageW          = user32.NewProc("GetMessageW")
	procTranslateMessage     = user32.NewProc("TranslateMessage")
	procDispatchMessageW     = user32.NewProc("DispatchMessageW")
	procPostQuitMessage      = user32.NewProc("PostQuitMessage")
	procPostMessageW         = user32.NewProc("PostMessageW")
	procSendMessageW         = user32.NewProc("SendMessageW")
	procShowWindow           = user32.NewProc("ShowWindow")
	procUpdateWindow         = user32.NewProc("UpdateWindow")
	procDestroyWindow        = user32.NewProc("DestroyWindow")
	procSetWindowsHookExW    = user32.NewProc("SetWindowsHookExW")
	procUnhookWindowsHookEx  = user32.NewProc("UnhookWindowsHookEx")
	procCallNextHookEx       = user32.NewProc("CallNextHookEx")
	procGetCursorPos         = user32.NewProc("GetCursorPos")
	procSetCursorPos         = user32.NewProc("SetCursorPos")
	procWindowFromPoint      = user32.NewProc("WindowFromPoint")
	procGetWindowTextW       = user32.NewProc("GetWindowTextW")
	procGetClassNameW        = user32.NewProc("GetClassNameW")
	procFindWindowW          = user32.NewProc("FindWindowW")
	procFindWindowExW        = user32.NewProc("FindWindowExW")
	procEnumWindows          = user32.NewProc("EnumWindows")
	procIsWindow             = user32.NewProc("IsWindow")
	procIsWindowVisible      = user32.NewProc("IsWindowVisible")
	procGetWindowRect        = user32.NewProc("GetWindowRect")
	procGetForegroundWindow  = user32.NewProc("GetForegroundWindow")
	procSetForegroundWindow  = user32.NewProc("SetForegroundWindow")
	procGetDlgCtrlID         = user32.NewProc("GetDlgCtrlID")
	procGetParent            = user32.NewProc("GetParent")
	procGetAncestor          = user32.NewProc("GetAncestor")
	procSendInput            = user32.NewProc("SendInput")
	procGetSystemMetrics     = user32.NewProc("GetSystemMetrics")
	procLoadCursorW          = user32.NewProc("LoadCursorW")
	procLoadIconW            = user32.NewProc("LoadIconW")
	procGetWindowThreadProcessId = user32.NewProc("GetWindowThreadProcessId")
	procCreatePopupMenu      = user32.NewProc("CreatePopupMenu")
	procInsertMenuItemW      = user32.NewProc("InsertMenuItemW")
	procTrackPopupMenu       = user32.NewProc("TrackPopupMenu")
	procDestroyMenu          = user32.NewProc("DestroyMenu")
	procSetTimer             = user32.NewProc("SetTimer")
	procKillTimer            = user32.NewProc("KillTimer")
	procGetKeyState          = user32.NewProc("GetKeyState")
	procSetWindowPos         = user32.NewProc("SetWindowPos")
	procScreenToClient       = user32.NewProc("ScreenToClient")
	procClientToScreen       = user32.NewProc("ClientToScreen")
	procGetWindowLongW       = user32.NewProc("GetWindowLongW")
	procMoveWindow           = user32.NewProc("MoveWindow")
	procBeginPaint           = user32.NewProc("BeginPaint")
	procEndPaint             = user32.NewProc("EndPaint")
	procFillRect             = user32.NewProc("FillRect")
	procDrawTextW            = user32.NewProc("DrawTextW")
	procInvalidateRect       = user32.NewProc("InvalidateRect")
	procGetClientRect        = user32.NewProc("GetClientRect")
	procMessageBoxW          = user32.NewProc("MessageBoxW")
	procEnumChildWindows     = user32.NewProc("EnumChildWindows")
	procRealChildWindowFromPoint = user32.NewProc("RealChildWindowFromPoint")

	// kernel32
	procGetModuleHandleW = kernel32.NewProc("GetModuleHandleW")
	procGetLastError     = kernel32.NewProc("GetLastError")
	procSleep            = kernel32.NewProc("Sleep")
	procGetTickCount     = kernel32.NewProc("GetTickCount")

	// shell32
	procShellNotifyIconW = shell32.NewProc("Shell_NotifyIconW")
	procExtractIconW     = shell32.NewProc("ExtractIconW")

	// ole32
	procCoInitializeEx   = ole32.NewProc("CoInitializeEx")
	procCoUninitialize   = ole32.NewProc("CoUninitialize")
	procCoCreateInstance  = ole32.NewProc("CoCreateInstance")
	procCoTaskMemFree    = ole32.NewProc("CoTaskMemFree")

	// oleaut32
	procSysFreeString    = oleaut32.NewProc("SysFreeString")
	procSysAllocString   = oleaut32.NewProc("SysAllocString")
	procVariantClear     = oleaut32.NewProc("VariantClear")

	// gdi32
	procCreateSolidBrush = gdi32.NewProc("CreateSolidBrush")
	procDeleteObject     = gdi32.NewProc("DeleteObject")
	procGetStockObject   = gdi32.NewProc("GetStockObject")
	procSelectObject     = gdi32.NewProc("SelectObject")
	procSetBkMode        = gdi32.NewProc("SetBkMode")
	procSetTextColor     = gdi32.NewProc("SetTextColor")
)

// Constants
const (
	WS_OVERLAPPED     = 0x00000000
	WS_CAPTION        = 0x00C00000
	WS_SYSMENU        = 0x00080000
	WS_MINIMIZEBOX    = 0x00020000
	WS_VISIBLE        = 0x10000000
	WS_CHILD          = 0x40000000
	WS_TABSTOP        = 0x00010000
	WS_EX_TOOLWINDOW  = 0x00000080
	WS_EX_TOPMOST     = 0x00000008
	WS_POPUP          = 0x80000000
	WS_BORDER         = 0x00800000
	WS_CLIPCHILDREN   = 0x02000000

	BS_PUSHBUTTON = 0x00000000
	BS_FLAT       = 0x00008000

	WM_CREATE      = 0x0001
	WM_DESTROY     = 0x0002
	WM_CLOSE       = 0x0010
	WM_PAINT       = 0x000F
	WM_COMMAND     = 0x0111
	WM_USER        = 0x0400
	WM_LBUTTONDOWN = 0x0201
	WM_LBUTTONUP   = 0x0202
	WM_RBUTTONDOWN = 0x0204
	WM_RBUTTONUP   = 0x0205
	WM_MOUSEMOVE   = 0x0200
	WM_TIMER       = 0x0113
	WM_CTLCOLORBTN = 0x0135
	WM_ERASEBKGND  = 0x0014

	WM_TRAYICON = WM_USER + 1

	SW_SHOW    = 5
	SW_HIDE    = 0
	SW_RESTORE = 9

	SM_CXSCREEN = 0
	SM_CYSCREEN = 1

	CS_HREDRAW = 0x0002
	CS_VREDRAW = 0x0001

	IDC_ARROW = 32512
	IDI_APPLICATION = 32512

	COLOR_WINDOW  = 5
	COLOR_BTNFACE = 15

	CW_USEDEFAULT = ^0x7FFFFFFF

	IMAGE_ICON = 1
	LR_DEFAULTSIZE = 0x00000040
	LR_SHARED      = 0x00008000

	NIM_ADD    = 0x00000000
	NIM_MODIFY = 0x00000001
	NIM_DELETE = 0x00000002
	NIF_MESSAGE = 0x00000001
	NIF_ICON    = 0x00000002
	NIF_TIP     = 0x00000004

	WH_MOUSE_LL    = 14
	WH_KEYBOARD_LL = 13

	HC_ACTION = 0

	TPM_LEFTALIGN   = 0x0000
	TPM_RIGHTBUTTON = 0x0002
	TPM_RETURNCMD   = 0x0100

	MIIM_STRING = 0x00000040
	MIIM_ID     = 0x00000002
	MIIM_STATE  = 0x00000001
	MFS_ENABLED = 0x00000000

	MF_BYCOMMAND = 0x00000000
	MF_STRING    = 0x00000000

	GA_ROOT      = 2
	GA_ROOTOWNER = 3

	INPUT_MOUSE    = 0
	INPUT_KEYBOARD = 1

	MOUSEEVENTF_LEFTDOWN  = 0x0002
	MOUSEEVENTF_LEFTUP    = 0x0004
	MOUSEEVENTF_RIGHTDOWN = 0x0008
	MOUSEEVENTF_RIGHTUP   = 0x0010
	MOUSEEVENTF_ABSOLUTE  = 0x8000
	MOUSEEVENTF_MOVE      = 0x0001

	KEYEVENTF_KEYUP      = 0x0002
	KEYEVENTF_UNICODE    = 0x0004
	KEYEVENTF_EXTENDEDKEY = 0x0001

	VK_RETURN  = 0x0D
	VK_TAB     = 0x09
	VK_ESCAPE  = 0x1B
	VK_BACK    = 0x08
	VK_SHIFT   = 0x10
	VK_CONTROL = 0x11
	VK_MENU    = 0x12

	GWL_STYLE = -16
	GWL_ID    = -12

	SWP_NOSIZE     = 0x0001
	SWP_NOMOVE     = 0x0002
	SWP_NOZORDER   = 0x0004
	SWP_SHOWWINDOW = 0x0040

	HWND_TOPMOST = ^uintptr(0)

	DT_CENTER     = 0x0001
	DT_VCENTER    = 0x0004
	DT_SINGLELINE = 0x0020

	TRANSPARENT = 1

	COINIT_APARTMENTTHREADED = 0x2
	COINIT_MULTITHREADED     = 0x0

	MB_OK          = 0x00000000
	MB_ICONERROR   = 0x00000010
	MB_ICONWARNING = 0x00000030
	MB_ICONINFO    = 0x00000040

	CLSCTX_INPROC_SERVER = 0x1
	CLSCTX_ALL           = 0x17
)

// Structures
type WNDCLASSEXW struct {
	CbSize        uint32
	Style         uint32
	LpfnWndProc   uintptr
	CbClsExtra    int32
	CbWndExtra    int32
	HInstance     syscall.Handle
	HIcon         syscall.Handle
	HCursor       syscall.Handle
	HbrBackground syscall.Handle
	LpszMenuName  *uint16
	LpszClassName *uint16
	HIconSm       syscall.Handle
}

type MSG struct {
	Hwnd    syscall.Handle
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      POINT
}

type POINT struct {
	X, Y int32
}

type RECT struct {
	Left, Top, Right, Bottom int32
}

type NOTIFYICONDATAW struct {
	CbSize           uint32
	HWnd             syscall.Handle
	UID              uint32
	UFlags           uint32
	UCallbackMessage uint32
	HIcon            syscall.Handle
	SzTip            [128]uint16
	DwState          uint32
	DwStateMask      uint32
	SzInfo           [256]uint16
	UVersion         uint32
	SzInfoTitle      [64]uint16
	DwInfoFlags      uint32
	GuidItem         [16]byte
	HBalloonIcon     syscall.Handle
}

type MSLLHOOKSTRUCT struct {
	Pt          POINT
	MouseData   uint32
	Flags       uint32
	Time        uint32
	DwExtraInfo uintptr
}

type KBDLLHOOKSTRUCT struct {
	VkCode      uint32
	ScanCode    uint32
	Flags       uint32
	Time        uint32
	DwExtraInfo uintptr
}

type MENUITEMINFOW struct {
	CbSize        uint32
	FMask         uint32
	FType         uint32
	FState        uint32
	WID           uint32
	HSubMenu      syscall.Handle
	HbmpChecked   syscall.Handle
	HbmpUnchecked syscall.Handle
	DwItemData    uintptr
	DwTypeData    *uint16
	Cch           uint32
	HbmpItem      syscall.Handle
}

type MOUSEINPUT struct {
	Dx          int32
	Dy          int32
	MouseData   uint32
	DwFlags     uint32
	Time        uint32
	_pad        uint32
	DwExtraInfo uintptr
}

type KEYBDINPUT struct {
	WVk         uint16
	WScan       uint16
	DwFlags     uint32
	Time        uint32
	_pad        uint32
	DwExtraInfo uintptr
}

type INPUT struct {
	Type uint32
	_pad uint32
	Data [32]byte // union: MOUSEINPUT(32) / KEYBDINPUT(24) / HARDWAREINPUT
}

type PAINTSTRUCT struct {
	HDC         uintptr
	FErase      int32
	RcPaint     RECT
	FRestore    int32
	FIncUpdate  int32
	RgbReserved [32]byte
}

// GUID struct
type GUID struct {
	Data1 uint32
	Data2 uint16
	Data3 uint16
	Data4 [8]byte
}

// Helper functions
func utf16PtrFromString(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(s)
	return p
}

func utf16FromString(s string) []uint16 {
	p, _ := syscall.UTF16FromString(s)
	return p
}

func utf16ToString(s []uint16) string {
	for i, c := range s {
		if c == 0 {
			return syscall.UTF16ToString(s[:i])
		}
	}
	return syscall.UTF16ToString(s)
}

func getModuleHandle() syscall.Handle {
	ret, _, _ := procGetModuleHandleW.Call(0)
	return syscall.Handle(ret)
}

func registerClassEx(wcx *WNDCLASSEXW) uint16 {
	ret, _, _ := procRegisterClassExW.Call(uintptr(unsafe.Pointer(wcx)))
	return uint16(ret)
}

func createWindowEx(exStyle uint32, className, windowName *uint16, style uint32, x, y, w, h int32, parent, menu, instance syscall.Handle, param unsafe.Pointer) syscall.Handle {
	ret, _, _ := procCreateWindowExW.Call(
		uintptr(exStyle),
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(windowName)),
		uintptr(style),
		uintptr(x), uintptr(y), uintptr(w), uintptr(h),
		uintptr(parent), uintptr(menu), uintptr(instance),
		uintptr(param),
	)
	return syscall.Handle(ret)
}

func showWindow(hwnd syscall.Handle, cmd int32) bool {
	ret, _, _ := procShowWindow.Call(uintptr(hwnd), uintptr(cmd))
	return ret != 0
}

func destroyWindow(hwnd syscall.Handle) {
	procDestroyWindow.Call(uintptr(hwnd))
}

func postQuitMessage(exitCode int32) {
	procPostQuitMessage.Call(uintptr(exitCode))
}

func postMessage(hwnd syscall.Handle, msg uint32, wParam, lParam uintptr) {
	procPostMessageW.Call(uintptr(hwnd), uintptr(msg), wParam, lParam)
}

func sendMessage(hwnd syscall.Handle, msg uint32, wParam, lParam uintptr) uintptr {
	ret, _, _ := procSendMessageW.Call(uintptr(hwnd), uintptr(msg), wParam, lParam)
	return ret
}

func defWindowProc(hwnd syscall.Handle, msg uint32, wParam, lParam uintptr) uintptr {
	ret, _, _ := procDefWindowProcW.Call(uintptr(hwnd), uintptr(msg), wParam, lParam)
	return ret
}

func getMessage(msg *MSG) int32 {
	ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(msg)), 0, 0, 0)
	return int32(ret)
}

func translateMessage(msg *MSG) {
	procTranslateMessage.Call(uintptr(unsafe.Pointer(msg)))
}

func dispatchMessage(msg *MSG) {
	procDispatchMessageW.Call(uintptr(unsafe.Pointer(msg)))
}

func getCursorPos() POINT {
	var pt POINT
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	return pt
}

func setCursorPos(x, y int32) {
	procSetCursorPos.Call(uintptr(x), uintptr(y))
}

func windowFromPoint(pt POINT) syscall.Handle {
	ret, _, _ := procWindowFromPoint.Call(uintptr(pt.X), uintptr(pt.Y))
	return syscall.Handle(ret)
}

func getWindowText(hwnd syscall.Handle) string {
	buf := make([]uint16, 256)
	procGetWindowTextW.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&buf[0])), 256)
	return utf16ToString(buf)
}

func getClassName(hwnd syscall.Handle) string {
	buf := make([]uint16, 256)
	procGetClassNameW.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&buf[0])), 256)
	return utf16ToString(buf)
}

func findWindow(className, windowName *uint16) syscall.Handle {
	ret, _, _ := procFindWindowW.Call(
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(windowName)),
	)
	return syscall.Handle(ret)
}

func isWindow(hwnd syscall.Handle) bool {
	ret, _, _ := procIsWindow.Call(uintptr(hwnd))
	return ret != 0
}

func isWindowVisible(hwnd syscall.Handle) bool {
	ret, _, _ := procIsWindowVisible.Call(uintptr(hwnd))
	return ret != 0
}

func getWindowRect(hwnd syscall.Handle) RECT {
	var r RECT
	procGetWindowRect.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&r)))
	return r
}

func getForegroundWindow() syscall.Handle {
	ret, _, _ := procGetForegroundWindow.Call()
	return syscall.Handle(ret)
}

func setForegroundWindow(hwnd syscall.Handle) {
	procSetForegroundWindow.Call(uintptr(hwnd))
}

func getDlgCtrlID(hwnd syscall.Handle) int32 {
	ret, _, _ := procGetDlgCtrlID.Call(uintptr(hwnd))
	return int32(ret)
}

func getParent(hwnd syscall.Handle) syscall.Handle {
	ret, _, _ := procGetParent.Call(uintptr(hwnd))
	return syscall.Handle(ret)
}

func getAncestor(hwnd syscall.Handle, flags uint32) syscall.Handle {
	ret, _, _ := procGetAncestor.Call(uintptr(hwnd), uintptr(flags))
	return syscall.Handle(ret)
}

func getWindowLong(hwnd syscall.Handle, index int32) int32 {
	ret, _, _ := procGetWindowLongW.Call(uintptr(hwnd), uintptr(index))
	return int32(ret)
}

func getSystemMetrics(index int32) int32 {
	ret, _, _ := procGetSystemMetrics.Call(uintptr(index))
	return int32(ret)
}

func setWindowsHookEx(idHook int32, lpfn uintptr, hMod syscall.Handle, threadId uint32) syscall.Handle {
	ret, _, _ := procSetWindowsHookExW.Call(uintptr(idHook), lpfn, uintptr(hMod), uintptr(threadId))
	return syscall.Handle(ret)
}

func unhookWindowsHookEx(hook syscall.Handle) {
	procUnhookWindowsHookEx.Call(uintptr(hook))
}

func callNextHookEx(hook syscall.Handle, nCode int32, wParam, lParam uintptr) uintptr {
	ret, _, _ := procCallNextHookEx.Call(uintptr(hook), uintptr(nCode), wParam, lParam)
	return ret
}

func shellNotifyIcon(message uint32, data *NOTIFYICONDATAW) bool {
	ret, _, _ := procShellNotifyIconW.Call(uintptr(message), uintptr(unsafe.Pointer(data)))
	return ret != 0
}

func loadIcon(instance syscall.Handle, iconName uintptr) syscall.Handle {
	ret, _, _ := procLoadIconW.Call(uintptr(instance), iconName)
	return syscall.Handle(ret)
}

func loadCursor(instance syscall.Handle, cursorName uintptr) syscall.Handle {
	ret, _, _ := procLoadCursorW.Call(uintptr(instance), cursorName)
	return syscall.Handle(ret)
}

func createPopupMenu() syscall.Handle {
	ret, _, _ := procCreatePopupMenu.Call()
	return syscall.Handle(ret)
}

func insertMenuItem(menu syscall.Handle, item uint32, byPosition bool, info *MENUITEMINFOW) {
	var bp uintptr
	if byPosition {
		bp = 1
	}
	procInsertMenuItemW.Call(uintptr(menu), uintptr(item), bp, uintptr(unsafe.Pointer(info)))
}

func trackPopupMenu(menu syscall.Handle, flags uint32, x, y int32, hwnd syscall.Handle) uint32 {
	ret, _, _ := procTrackPopupMenu.Call(uintptr(menu), uintptr(flags), uintptr(x), uintptr(y), 0, uintptr(hwnd), 0)
	return uint32(ret)
}

func destroyMenu(menu syscall.Handle) {
	procDestroyMenu.Call(uintptr(menu))
}

func setTimer(hwnd syscall.Handle, id uintptr, elapse uint32, timerFunc uintptr) {
	procSetTimer.Call(uintptr(hwnd), id, uintptr(elapse), timerFunc)
}

func killTimer(hwnd syscall.Handle, id uintptr) {
	procKillTimer.Call(uintptr(hwnd), id)
}

func messageBox(hwnd syscall.Handle, text, caption *uint16, mbType uint32) {
	procMessageBoxW.Call(uintptr(hwnd), uintptr(unsafe.Pointer(text)), uintptr(unsafe.Pointer(caption)), uintptr(mbType))
}

func sendInput(inputs []INPUT) uint32 {
	if len(inputs) == 0 {
		return 0
	}
	ret, _, _ := procSendInput.Call(
		uintptr(len(inputs)),
		uintptr(unsafe.Pointer(&inputs[0])),
		uintptr(unsafe.Sizeof(inputs[0])),
	)
	return uint32(ret)
}

func screenToClient(hwnd syscall.Handle, pt *POINT) {
	procScreenToClient.Call(uintptr(hwnd), uintptr(unsafe.Pointer(pt)))
}

func clientToScreen(hwnd syscall.Handle, pt *POINT) {
	procClientToScreen.Call(uintptr(hwnd), uintptr(unsafe.Pointer(pt)))
}

func getClientRect(hwnd syscall.Handle) RECT {
	var r RECT
	procGetClientRect.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&r)))
	return r
}

func beginPaint(hwnd syscall.Handle, ps *PAINTSTRUCT) uintptr {
	ret, _, _ := procBeginPaint.Call(uintptr(hwnd), uintptr(unsafe.Pointer(ps)))
	return ret
}

func endPaint(hwnd syscall.Handle, ps *PAINTSTRUCT) {
	procEndPaint.Call(uintptr(hwnd), uintptr(unsafe.Pointer(ps)))
}

func fillRect(hdc uintptr, rect *RECT, brush uintptr) {
	procFillRect.Call(hdc, uintptr(unsafe.Pointer(rect)), brush)
}

func drawText(hdc uintptr, text *uint16, count int32, rect *RECT, format uint32) {
	procDrawTextW.Call(hdc, uintptr(unsafe.Pointer(text)), uintptr(count), uintptr(unsafe.Pointer(rect)), uintptr(format))
}

func invalidateRect(hwnd syscall.Handle, rect *RECT, erase bool) {
	var e uintptr
	if erase {
		e = 1
	}
	procInvalidateRect.Call(uintptr(hwnd), uintptr(unsafe.Pointer(rect)), e)
}

func enumChildWindows(hwnd syscall.Handle, callback uintptr, lParam uintptr) {
	procEnumChildWindows.Call(uintptr(hwnd), callback, lParam)
}

func realChildWindowFromPoint(hwnd syscall.Handle, pt POINT) syscall.Handle {
	ret, _, _ := procRealChildWindowFromPoint.Call(uintptr(hwnd), uintptr(pt.X), uintptr(pt.Y))
	return syscall.Handle(ret)
}

func getTickCount() uint32 {
	ret, _, _ := procGetTickCount.Call()
	return uint32(ret)
}

func sleep(ms uint32) {
	procSleep.Call(uintptr(ms))
}
