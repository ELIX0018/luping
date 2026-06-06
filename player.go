package main

import (
	"fmt"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

// Player handles playback of recorded actions
type Player struct {
	mu       sync.Mutex
	playing  bool
	stopCh   chan struct{}
	statusFn func(string)
}

func NewPlayer() *Player {
	return &Player{}
}

func (p *Player) IsPlaying() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.playing
}

func (p *Player) Stop() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.playing && p.stopCh != nil {
		close(p.stopCh)
	}
}

func (p *Player) Play(rec *Recording, statusFn func(string)) error {
	p.mu.Lock()
	if p.playing {
		p.mu.Unlock()
		return fmt.Errorf("already playing")
	}
	p.playing = true
	p.stopCh = make(chan struct{})
	p.statusFn = statusFn
	p.mu.Unlock()

	go func() {
		defer func() {
			p.mu.Lock()
			p.playing = false
			p.mu.Unlock()
			if statusFn != nil {
				statusFn("播放完成")
			}
		}()

		// Check initial state
		if rec.InitialWindow != "" {
			p.setStatus(fmt.Sprintf("等待窗口: %s", rec.InitialWindow))
			if !p.waitForWindow(rec.InitialWindow, rec.InitialWindowClass, 30000) {
				p.setStatus("错误: 初始窗口未找到")
				return
			}
		}

		for i, action := range rec.Actions {
			// Check if stopped
			select {
			case <-p.stopCh:
				p.setStatus("播放已停止")
				return
			default:
			}

			p.setStatus(fmt.Sprintf("执行步骤 %d/%d: %s", i+1, len(rec.Actions), actionDesc(action)))

			if err := p.executeAction(action); err != nil {
				p.setStatus(fmt.Sprintf("错误 步骤%d: %s", i+1, err.Error()))
				return
			}
		}
	}()
	return nil
}

func (p *Player) setStatus(s string) {
	if p.statusFn != nil {
		p.statusFn(s)
	}
}

func (p *Player) executeAction(action RecordedAction) error {
	switch action.Type {
	case ActionClick:
		return p.doClick(action.Element, false)
	case ActionDoubleClick:
		return p.doDoubleClick(action.Element)
	case ActionRightClick:
		return p.doClick(action.Element, true)
	case ActionType_Input:
		return p.doInput(action.Element, action.Text)
	case ActionKeyPress:
		return p.doKeyPress(action.VKey)
	case ActionWaitWindow:
		if action.WaitWindowTitle == "" && action.WaitWindowClass == "" {
			return nil // skip empty waits
		}
		if !p.waitForWindow(action.WaitWindowTitle, action.WaitWindowClass, action.WaitTimeout) {
			// Don't fail hard on wait timeout - continue with best effort
			p.setStatus(fmt.Sprintf("等待窗口超时(继续执行): %s", action.WaitWindowTitle))
		}
	case ActionWaitClose:
		if action.WaitWindowTitle == "" && action.WaitWindowClass == "" {
			return nil
		}
		if !p.waitForWindowClose(action.WaitWindowTitle, action.WaitWindowClass, action.WaitTimeout) {
			p.setStatus(fmt.Sprintf("等待窗口关闭超时(继续执行): %s", action.WaitWindowTitle))
		}
	case ActionDelay:
		return p.doDelay(action.DelayMs)
	}
	return nil
}

func (p *Player) doClick(elem ElementInfo, rightClick bool) error {
	pt, err := p.locateElement(elem)
	if err != nil {
		return err
	}

	// Move cursor and click
	setCursorPos(pt.X, pt.Y)
	time.Sleep(80 * time.Millisecond)

	if rightClick {
		mouseClick(pt.X, pt.Y, true)
	} else {
		mouseClick(pt.X, pt.Y, false)
	}
	time.Sleep(150 * time.Millisecond)
	return nil
}

func (p *Player) doDoubleClick(elem ElementInfo) error {
	pt, err := p.locateElement(elem)
	if err != nil {
		return err
	}

	setCursorPos(pt.X, pt.Y)
	time.Sleep(50 * time.Millisecond)
	mouseClick(pt.X, pt.Y, false)
	time.Sleep(50 * time.Millisecond)
	mouseClick(pt.X, pt.Y, false)
	return nil
}

func (p *Player) doInput(elem ElementInfo, text string) error {
	// First click the target to focus it
	pt, err := p.locateElement(elem)
	if err == nil {
		setCursorPos(pt.X, pt.Y)
		time.Sleep(50 * time.Millisecond)
		mouseClick(pt.X, pt.Y, false)
		time.Sleep(100 * time.Millisecond)
	}

	// Send text using SendInput with unicode characters
	for _, ch := range text {
		sendUnicodeChar(ch)
		time.Sleep(20 * time.Millisecond)
	}
	return nil
}

func (p *Player) doKeyPress(vk uint32) error {
	sendVKey(vk)
	time.Sleep(50 * time.Millisecond)
	return nil
}

func (p *Player) doDelay(ms int64) error {
	if ms > 5000 {
		ms = 5000 // Cap delay at 5 seconds during playback
	}
	timer := time.NewTimer(time.Duration(ms) * time.Millisecond)
	select {
	case <-timer.C:
	case <-p.stopCh:
		timer.Stop()
	}
	return nil
}

// locateElement finds the screen position of the target element
func (p *Player) locateElement(elem ElementInfo) (POINT, error) {
	// Strategy 1: Find by UI Automation (AutomationId + Window context)
	if elem.AutomationId != "" || (elem.Name != "" && elem.ControlType != 0) {
		pt, found := p.findByUIAutomation(elem)
		if found {
			return pt, nil
		}
	}

	// Strategy 2: Find by dialog control ID within the window
	if elem.DlgCtrlId != 0 && elem.WindowTitle != "" {
		pt, found := p.findByDlgCtrlId(elem)
		if found {
			return pt, nil
		}
	}

	// Strategy 3: Find by class name and text within the window
	if elem.ClassName != "" && elem.WindowTitle != "" {
		pt, found := p.findByClassAndText(elem)
		if found {
			return pt, nil
		}
	}

	// Strategy 4: Fallback to absolute coordinates
	if elem.AbsX != 0 || elem.AbsY != 0 {
		return POINT{X: elem.AbsX, Y: elem.AbsY}, nil
	}

	return POINT{}, fmt.Errorf("无法定位控件: %s/%s", elem.Name, elem.AutomationId)
}

func (p *Player) findByUIAutomation(elem ElementInfo) (POINT, bool) {
	// First find the parent window
	parentWnd := p.findTargetWindow(elem.WindowTitle, elem.WindowClass)
	if parentWnd == 0 {
		return POINT{}, false
	}

	// Get the UIA element for the window
	parentElem := uiaElementFromHandle(parentWnd)
	if parentElem == nil {
		return POINT{}, false
	}
	defer elemRelease(parentElem)

	// Search by AutomationId first (most reliable)
	if elem.AutomationId != "" {
		v := variantBSTR(elem.AutomationId)
		cond := uiaCreatePropertyCondition(UIA_AutomationIdPropertyId, v)
		freeVariantBSTR(&v)
		if cond != nil {
			found := elemFindFirst(parentElem, TreeScope_Subtree, cond)
			condRelease(cond)
			if found != nil {
				pt, ok := p.getElementCenter(found, elem)
				elemRelease(found)
				if ok {
					return pt, true
				}
			}
		}
	}

	// Search by Name + ControlType
	if elem.Name != "" && elem.ControlType != 0 {
		vName := variantBSTR(elem.Name)
		nameCond := uiaCreatePropertyCondition(UIA_NamePropertyId, vName)
		freeVariantBSTR(&vName)
		typeCond := uiaCreatePropertyCondition(UIA_ControlTypePropertyId, variantInt32(elem.ControlType))
		if nameCond != nil && typeCond != nil {
			andCond := uiaCreateAndCondition(nameCond, typeCond)
			if andCond != nil {
				found := elemFindFirst(parentElem, TreeScope_Subtree, andCond)
				condRelease(andCond)
				if found != nil {
					pt, ok := p.getElementCenter(found, elem)
					elemRelease(found)
					condRelease(nameCond)
					condRelease(typeCond)
					if ok {
						return pt, true
					}
				}
			}
		}
		if nameCond != nil {
			condRelease(nameCond)
		}
		if typeCond != nil {
			condRelease(typeCond)
		}
	}

	// Search by Name only
	if elem.Name != "" {
		vName := variantBSTR(elem.Name)
		cond := uiaCreatePropertyCondition(UIA_NamePropertyId, vName)
		freeVariantBSTR(&vName)
		if cond != nil {
			found := elemFindFirst(parentElem, TreeScope_Subtree, cond)
			condRelease(cond)
			if found != nil {
				pt, ok := p.getElementCenter(found, elem)
				elemRelease(found)
				if ok {
					return pt, true
				}
			}
		}
	}

	return POINT{}, false
}

func (p *Player) findByDlgCtrlId(elem ElementInfo) (POINT, bool) {
	wnd := p.findTargetWindow(elem.WindowTitle, elem.WindowClass)
	if wnd == 0 {
		return POINT{}, false
	}

	// Enumerate child windows to find the one with matching control ID
	type findResult struct {
		hwnd  syscall.Handle
		found bool
	}
	result := &findResult{}
	targetId := elem.DlgCtrlId

	callback := syscall.NewCallback(func(hwnd syscall.Handle, lParam uintptr) uintptr {
		res := (*findResult)(unsafe.Pointer(lParam))
		ctrlId := getDlgCtrlID(hwnd)
		if ctrlId == targetId {
			res.hwnd = hwnd
			res.found = true
			return 0 // stop enumeration
		}
		return 1 // continue
	})

	enumChildWindows(wnd, callback, uintptr(unsafe.Pointer(result)))

	if result.found && result.hwnd != 0 {
		rect := getWindowRect(result.hwnd)
		cx := (rect.Left + rect.Right) / 2
		cy := (rect.Top + rect.Bottom) / 2
		if elem.RelX > 0 && elem.RelY > 0 {
			w := rect.Right - rect.Left
			h := rect.Bottom - rect.Top
			cx = rect.Left + int32(float64(w)*elem.RelX)
			cy = rect.Top + int32(float64(h)*elem.RelY)
		}
		return POINT{X: cx, Y: cy}, true
	}

	return POINT{}, false
}

func (p *Player) findByClassAndText(elem ElementInfo) (POINT, bool) {
	wnd := p.findTargetWindow(elem.WindowTitle, elem.WindowClass)
	if wnd == 0 {
		return POINT{}, false
	}

	type findResult struct {
		hwnd  syscall.Handle
		found bool
		index int
	}
	result := &findResult{}
	targetClass := elem.ClassName
	targetName := elem.Name
	targetIndex := elem.SiblingIndex

	callback := syscall.NewCallback(func(hwnd syscall.Handle, lParam uintptr) uintptr {
		res := (*findResult)(unsafe.Pointer(lParam))
		cn := getClassName(hwnd)
		if cn == targetClass {
			if targetName == "" || getWindowText(hwnd) == targetName {
				if res.index == targetIndex {
					res.hwnd = hwnd
					res.found = true
					return 0
				}
				res.index++
			}
		}
		return 1
	})

	enumChildWindows(wnd, callback, uintptr(unsafe.Pointer(result)))

	if result.found && result.hwnd != 0 {
		rect := getWindowRect(result.hwnd)
		cx := (rect.Left + rect.Right) / 2
		cy := (rect.Top + rect.Bottom) / 2
		if elem.RelX > 0 && elem.RelY > 0 {
			w := rect.Right - rect.Left
			h := rect.Bottom - rect.Top
			cx = rect.Left + int32(float64(w)*elem.RelX)
			cy = rect.Top + int32(float64(h)*elem.RelY)
		}
		return POINT{X: cx, Y: cy}, true
	}
	return POINT{}, false
}

func (p *Player) getElementCenter(elem *IUIAutomationElement, info ElementInfo) (POINT, bool) {
	// Try to get the native window handle for the bounding rect
	hwnd := elemGetNativeWindowHandle(elem)
	if hwnd != 0 {
		rect := getWindowRect(hwnd)
		if rect.Right > rect.Left && rect.Bottom > rect.Top {
			if info.RelX > 0 && info.RelY > 0 {
				w := rect.Right - rect.Left
				h := rect.Bottom - rect.Top
				return POINT{
					X: rect.Left + int32(float64(w)*info.RelX),
					Y: rect.Top + int32(float64(h)*info.RelY),
				}, true
			}
			return POINT{
				X: (rect.Left + rect.Right) / 2,
				Y: (rect.Top + rect.Bottom) / 2,
			}, true
		}
	}

	// Fallback: use recorded absolute position if we found the element by automation
	if info.AbsX != 0 || info.AbsY != 0 {
		// Adjust based on parent window offset difference
		parentWnd := p.findTargetWindow(info.WindowTitle, info.WindowClass)
		if parentWnd != 0 {
			return POINT{X: info.AbsX, Y: info.AbsY}, true
		}
	}

	return POINT{}, false
}

func (p *Player) findTargetWindow(title, class string) syscall.Handle {
	if title == "" && class == "" {
		return 0
	}

	// Try exact match first
	var classPtr, titlePtr *uint16
	if class != "" {
		classPtr = utf16PtrFromString(class)
	}
	if title != "" {
		titlePtr = utf16PtrFromString(title)
	}

	hwnd := findWindow(classPtr, titlePtr)
	if hwnd != 0 {
		return hwnd
	}

	// Try partial title match via enumeration
	if title != "" {
		type enumResult struct {
			hwnd  syscall.Handle
			found bool
		}
		result := &enumResult{}
		searchTitle := title

		callback := syscall.NewCallback(func(hwnd syscall.Handle, lParam uintptr) uintptr {
			res := (*enumResult)(unsafe.Pointer(lParam))
			if !isWindowVisible(hwnd) {
				return 1
			}
			wTitle := getWindowText(hwnd)
			if wTitle == searchTitle {
				res.hwnd = hwnd
				res.found = true
				return 0
			}
			// Partial match
			if len(wTitle) > 0 && len(searchTitle) > 0 {
				if containsString(wTitle, searchTitle) || containsString(searchTitle, wTitle) {
					res.hwnd = hwnd
					res.found = true
					return 0
				}
			}
			return 1
		})

		procEnumWindows.Call(callback, uintptr(unsafe.Pointer(result)))
		if result.found {
			return result.hwnd
		}
	}

	return 0
}

// waitForWindow waits for a window with the given title/class to appear
func (p *Player) waitForWindow(title, class string, timeoutMs int64) bool {
	if timeoutMs <= 0 {
		timeoutMs = 10000
	}

	deadline := time.Now().Add(time.Duration(timeoutMs) * time.Millisecond)
	for time.Now().Before(deadline) {
		select {
		case <-p.stopCh:
			return false
		default:
		}

		hwnd := p.findTargetWindow(title, class)
		if hwnd != 0 && isWindowVisible(hwnd) {
			time.Sleep(200 * time.Millisecond) // Give window time to fully initialize
			return true
		}
		time.Sleep(200 * time.Millisecond)
	}
	return false
}

// waitForWindowClose waits for a window to disappear
func (p *Player) waitForWindowClose(title, class string, timeoutMs int64) bool {
	if timeoutMs <= 0 {
		timeoutMs = 10000
	}

	deadline := time.Now().Add(time.Duration(timeoutMs) * time.Millisecond)
	for time.Now().Before(deadline) {
		select {
		case <-p.stopCh:
			return false
		default:
		}

		hwnd := p.findTargetWindow(title, class)
		if hwnd == 0 || !isWindowVisible(hwnd) {
			return true
		}
		time.Sleep(200 * time.Millisecond)
	}
	return false
}

// Input simulation helpers
func mouseClick(x, y int32, right bool) {
	screenWidth := getSystemMetrics(SM_CXSCREEN)
	screenHeight := getSystemMetrics(SM_CYSCREEN)

	absX := int32(float64(x) * 65535.0 / float64(screenWidth))
	absY := int32(float64(y) * 65535.0 / float64(screenHeight))

	var downFlag, upFlag uint32
	if right {
		downFlag = MOUSEEVENTF_RIGHTDOWN
		upFlag = MOUSEEVENTF_RIGHTUP
	} else {
		downFlag = MOUSEEVENTF_LEFTDOWN
		upFlag = MOUSEEVENTF_LEFTUP
	}

	inputs := make([]INPUT, 2)

	// Mouse down
	inputs[0].Type = INPUT_MOUSE
	mi := (*MOUSEINPUT)(unsafe.Pointer(&inputs[0].Data))
	mi.Dx = absX
	mi.Dy = absY
	mi.DwFlags = MOUSEEVENTF_ABSOLUTE | MOUSEEVENTF_MOVE | downFlag

	// Mouse up
	inputs[1].Type = INPUT_MOUSE
	mi2 := (*MOUSEINPUT)(unsafe.Pointer(&inputs[1].Data))
	mi2.Dx = absX
	mi2.Dy = absY
	mi2.DwFlags = MOUSEEVENTF_ABSOLUTE | MOUSEEVENTF_MOVE | upFlag

	sendInput(inputs)
}

func sendUnicodeChar(ch rune) {
	inputs := make([]INPUT, 2)

	// Key down
	inputs[0].Type = INPUT_KEYBOARD
	ki := (*KEYBDINPUT)(unsafe.Pointer(&inputs[0].Data))
	ki.WScan = uint16(ch)
	ki.DwFlags = KEYEVENTF_UNICODE

	// Key up
	inputs[1].Type = INPUT_KEYBOARD
	ki2 := (*KEYBDINPUT)(unsafe.Pointer(&inputs[1].Data))
	ki2.WScan = uint16(ch)
	ki2.DwFlags = KEYEVENTF_UNICODE | KEYEVENTF_KEYUP

	sendInput(inputs)
}

func sendVKey(vk uint32) {
	inputs := make([]INPUT, 2)

	// Key down
	inputs[0].Type = INPUT_KEYBOARD
	ki := (*KEYBDINPUT)(unsafe.Pointer(&inputs[0].Data))
	ki.WVk = uint16(vk)

	// Key up
	inputs[1].Type = INPUT_KEYBOARD
	ki2 := (*KEYBDINPUT)(unsafe.Pointer(&inputs[1].Data))
	ki2.WVk = uint16(vk)
	ki2.DwFlags = KEYEVENTF_KEYUP

	sendInput(inputs)
}

// Simple string contains
func containsString(s, substr string) bool {
	if len(substr) > len(s) {
		return false
	}
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func actionDesc(a RecordedAction) string {
	switch a.Type {
	case ActionClick:
		name := a.Element.Name
		if name == "" {
			name = a.Element.AutomationId
		}
		if name == "" {
			name = a.Element.ClassName
		}
		return fmt.Sprintf("点击 [%s]", name)
	case ActionRightClick:
		return fmt.Sprintf("右键点击 [%s]", a.Element.Name)
	case ActionType_Input:
		return fmt.Sprintf("输入文本 (%d字符)", len(a.Text))
	case ActionKeyPress:
		return fmt.Sprintf("按键 0x%X", a.VKey)
	case ActionWaitWindow:
		return fmt.Sprintf("等待窗口 [%s]", a.WaitWindowTitle)
	case ActionWaitClose:
		return fmt.Sprintf("等待关闭 [%s]", a.WaitWindowTitle)
	case ActionDelay:
		return fmt.Sprintf("延迟 %dms", a.DelayMs)
	default:
		return string(a.Type)
	}
}
