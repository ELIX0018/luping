package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

const (
	IDM_SHOW    = 1001
	IDM_EXIT    = 1002
	IDM_RECORD  = 1003
	IDM_STOP    = 1004
	IDM_PLAY    = 1005

	BTN_RECORD = 2001
	BTN_STOP   = 2002
	BTN_PLAY   = 2003

	TIMER_STATUS = 1
)

var (
	mainWnd    uintptr
	controlWnd uintptr
	statusText string = "就绪"

	btnRecord syscall.Handle
	btnStop   syscall.Handle
	btnPlay   syscall.Handle

	nid NOTIFYICONDATAW

	recorder *Recorder
	player   *Player
)

func createTrayIcon(hwnd syscall.Handle) {
	nid.CbSize = uint32(unsafe.Sizeof(nid))
	nid.HWnd = hwnd
	nid.UID = 1
	nid.UFlags = NIF_MESSAGE | NIF_ICON | NIF_TIP
	nid.UCallbackMessage = WM_TRAYICON
	nid.HIcon = loadIcon(0, IDI_APPLICATION)

	tip := utf16FromString("操作录制回放工具")
	copy(nid.SzTip[:], tip)

	shellNotifyIcon(NIM_ADD, &nid)
}

func removeTrayIcon() {
	shellNotifyIcon(NIM_DELETE, &nid)
}

func showTrayMenu(hwnd syscall.Handle) {
	menu := createPopupMenu()

	addMenuItem(menu, IDM_SHOW, "显示控制面板")
	addMenuItem(menu, IDM_EXIT, "退出")

	pt := getCursorPos()
	setForegroundWindow(hwnd)
	cmd := trackPopupMenu(menu, TPM_LEFTALIGN|TPM_RIGHTBUTTON|TPM_RETURNCMD, pt.X, pt.Y, hwnd)
	postMessage(hwnd, 0, 0, 0) // Close the menu

	switch cmd {
	case IDM_SHOW:
		showControlWindow()
	case IDM_EXIT:
		removeTrayIcon()
		postQuitMessage(0)
	}

	destroyMenu(menu)
}

func addMenuItem(menu syscall.Handle, id uint32, text string) {
	mi := MENUITEMINFOW{
		CbSize:     uint32(unsafe.Sizeof(MENUITEMINFOW{})),
		FMask:      MIIM_STRING | MIIM_ID | MIIM_STATE,
		FState:     MFS_ENABLED,
		WID:        id,
		DwTypeData: utf16PtrFromString(text),
	}
	mi.Cch = uint32(len(text))
	insertMenuItem(menu, id, false, &mi)
}

func showControlWindow() {
	if controlWnd != 0 {
		showWindow(syscall.Handle(controlWnd), SW_SHOW)
		setForegroundWindow(syscall.Handle(controlWnd))
		return
	}
	createControlWindow()
}

func createControlWindow() {
	className := utf16PtrFromString("WinRecorderCtrl")
	hInst := getModuleHandle()

	wc := WNDCLASSEXW{
		CbSize:        uint32(unsafe.Sizeof(WNDCLASSEXW{})),
		Style:         CS_HREDRAW | CS_VREDRAW,
		LpfnWndProc:   syscall.NewCallback(ctrlWndProc),
		HInstance:     hInst,
		HCursor:       loadCursor(0, IDC_ARROW),
		HbrBackground: syscall.Handle(COLOR_BTNFACE + 1),
		LpszClassName: className,
		HIcon:         loadIcon(0, IDI_APPLICATION),
	}

	registerClassEx(&wc)

	// Calculate center position
	screenW := getSystemMetrics(SM_CXSCREEN)
	screenH := getSystemMetrics(SM_CYSCREEN)
	winW := int32(320)
	winH := int32(200)
	x := (screenW - winW) / 2
	y := (screenH - winH) / 2

	hwnd := createWindowEx(
		WS_EX_TOOLWINDOW|WS_EX_TOPMOST,
		className,
		utf16PtrFromString("操作录制回放"),
		WS_OVERLAPPED|WS_CAPTION|WS_SYSMENU|WS_CLIPCHILDREN,
		x, y, winW, winH,
		0, 0, hInst, nil,
	)

	controlWnd = uintptr(hwnd)

	// Create buttons
	btnClassName := utf16PtrFromString("BUTTON")

	btnRecord = createWindowEx(0, btnClassName, utf16PtrFromString("● 录制"),
		WS_CHILD|WS_VISIBLE|WS_TABSTOP|BS_PUSHBUTTON|BS_FLAT,
		20, 60, 80, 35,
		hwnd, syscall.Handle(BTN_RECORD), hInst, nil)

	btnStop = createWindowEx(0, btnClassName, utf16PtrFromString("■ 停止"),
		WS_CHILD|WS_VISIBLE|WS_TABSTOP|BS_PUSHBUTTON|BS_FLAT,
		120, 60, 80, 35,
		hwnd, syscall.Handle(BTN_STOP), hInst, nil)

	btnPlay = createWindowEx(0, btnClassName, utf16PtrFromString("▶ 回放"),
		WS_CHILD|WS_VISIBLE|WS_TABSTOP|BS_PUSHBUTTON|BS_FLAT,
		220, 60, 80, 35,
		hwnd, syscall.Handle(BTN_PLAY), hInst, nil)

	// Set timer for status updates
	setTimer(hwnd, TIMER_STATUS, 500, 0)

	showWindow(hwnd, SW_SHOW)
	updateWindow(hwnd)
}

func updateWindow(hwnd syscall.Handle) {
	procUpdateWindow.Call(uintptr(hwnd))
}

func ctrlWndProc(hwnd syscall.Handle, msg uint32, wParam, lParam uintptr) uintptr {
	switch msg {
	case WM_PAINT:
		var ps PAINTSTRUCT
		hdc := beginPaint(hwnd, &ps)

		// Draw status area
		clientRect := getClientRect(hwnd)

		// Title area
		titleRect := RECT{Left: 0, Top: 5, Right: clientRect.Right, Bottom: 40}
		setTextColor(hdc, 0x00333333)
		setBkMode(hdc, TRANSPARENT)
		titleText := utf16PtrFromString("Windows 操作录制回放工具")
		drawText(hdc, titleText, -1, &titleRect, DT_CENTER|DT_SINGLELINE|DT_VCENTER)

		// Status bar at bottom
		statusRect := RECT{Left: 10, Top: 110, Right: clientRect.Right - 10, Bottom: 160}
		brush := createSolidBrush(0x00F0F0F0)
		fillRect(hdc, &statusRect, brush)
		deleteBrush(brush)

		// Draw status text
		statusRect.Left += 10
		statusRect.Top += 5
		statusStr := utf16PtrFromString("状态: " + statusText)
		setTextColor(hdc, 0x00555555)
		drawText(hdc, statusStr, -1, &statusRect, DT_SINGLELINE|DT_VCENTER)

		endPaint(hwnd, &ps)
		return 0

	case WM_COMMAND:
		cmdId := int32(wParam & 0xFFFF)
		switch cmdId {
		case BTN_RECORD:
			handleRecord()
		case BTN_STOP:
			handleStop()
		case BTN_PLAY:
			handlePlay()
		}
		return 0

	case WM_TIMER:
		if wParam == TIMER_STATUS {
			invalidateRect(hwnd, nil, true)
		}
		return 0

	case WM_CLOSE:
		showWindow(hwnd, SW_HIDE)
		return 0

	case WM_DESTROY:
		killTimer(hwnd, TIMER_STATUS)
		controlWnd = 0
		return 0
	}

	return defWindowProc(hwnd, msg, wParam, lParam)
}

func handleRecord() {
	if recorder.IsRecording() {
		return
	}
	if player.IsPlaying() {
		player.Stop()
	}

	statusText = "录制中... (操作将被记录)"
	recorder.StartRecording()
	invalidateRect(syscall.Handle(controlWnd), nil, true)
}

func handleStop() {
	if recorder.IsRecording() {
		rec := recorder.StopRecording()
		if rec != nil && len(rec.Actions) > 0 {
			filePath := GetRecordingFilePath()
			err := SaveRecording(rec, filePath)
			if err != nil {
				statusText = "保存失败: " + err.Error()
			} else {
				statusText = fmt.Sprintf("已保存 %d 个操作", len(rec.Actions))
			}
		} else {
			statusText = "未录制到操作"
		}
	} else if player.IsPlaying() {
		player.Stop()
		statusText = "播放已停止"
	}
	invalidateRect(syscall.Handle(controlWnd), nil, true)
}

func handlePlay() {
	if recorder.IsRecording() {
		return
	}
	if player.IsPlaying() {
		return
	}

	filePath := GetRecordingFilePath()
	rec, err := LoadRecording(filePath)
	if err != nil {
		statusText = "加载录制失败: " + err.Error()
		invalidateRect(syscall.Handle(controlWnd), nil, true)
		return
	}

	if len(rec.Actions) == 0 {
		statusText = "录制为空"
		invalidateRect(syscall.Handle(controlWnd), nil, true)
		return
	}

	statusText = "回放中..."
	player.Play(rec, func(s string) {
		statusText = s
	})
}

func setTextColor(hdc uintptr, color uint32) {
	procSetTextColor.Call(hdc, uintptr(color))
}

func setBkMode(hdc uintptr, mode int32) {
	procSetBkMode.Call(hdc, uintptr(mode))
}

func createSolidBrush(color uint32) uintptr {
	ret, _, _ := procCreateSolidBrush.Call(uintptr(color))
	return ret
}

func deleteBrush(brush uintptr) {
	procDeleteObject.Call(brush)
}
