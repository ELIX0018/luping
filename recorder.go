package main

import (
	"sync"
	"syscall"
	"time"
	"unsafe"
)

// Recorder handles recording of UI actions
type Recorder struct {
	mu        sync.Mutex
	recording bool
	actions   []RecordedAction
	lastTime  time.Time

	mouseHook    syscall.Handle
	keyboardHook syscall.Handle

	// Pending text input accumulator
	pendingText    string
	pendingElement ElementInfo
	hasTarget      bool

	// Callback to notify UI
	onAction func(action RecordedAction)
}

// Pending hook event data stored in a ring buffer to avoid allocation in hooks
type mouseEvent struct {
	pt     POINT
	button uint32 // WM_LBUTTONDOWN, WM_RBUTTONDOWN
}

type keyEvent struct {
	vkCode uint32
	isDown bool
}

const maxPendingEvents = 64

var (
	globalRecorder *Recorder

	// Ring buffers for hook data - hooks write, message handler reads
	pendingMouseEvents [maxPendingEvents]mouseEvent
	mouseWriteIdx      uint32
	mouseReadIdx       uint32

	pendingKeyEvents [maxPendingEvents]keyEvent
	keyWriteIdx      uint32
	keyReadIdx       uint32

	// Pre-allocated callbacks (syscall.NewCallback has a global limit)
	mouseHookCallback    uintptr
	keyboardHookCallback uintptr
)

func init() {
	mouseHookCallback = syscall.NewCallback(mouseHookProc)
	keyboardHookCallback = syscall.NewCallback(keyboardHookProc)
}

func NewRecorder() *Recorder {
	r := &Recorder{}
	globalRecorder = r
	return r
}

func (r *Recorder) StartRecording() {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.recording = true
	r.actions = nil
	r.lastTime = time.Now()
	r.pendingText = ""
	r.hasTarget = false

	// Reset event buffers
	mouseWriteIdx = 0
	mouseReadIdx = 0
	keyWriteIdx = 0
	keyReadIdx = 0

	hInst := getModuleHandle()

	// Install low-level mouse hook (using pre-allocated callback)
	r.mouseHook = setWindowsHookEx(
		WH_MOUSE_LL,
		mouseHookCallback,
		hInst,
		0,
	)

	// Install low-level keyboard hook (using pre-allocated callback)
	r.keyboardHook = setWindowsHookEx(
		WH_KEYBOARD_LL,
		keyboardHookCallback,
		hInst,
		0,
	)

	logMsg("录制已启动, mouseHook=" + itoa(int(r.mouseHook)) + " kbHook=" + itoa(int(r.keyboardHook)))
}

func (r *Recorder) StopRecording() *Recording {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.recording = false

	// Flush pending text
	r.flushPendingText()

	// Unhook
	if r.mouseHook != 0 {
		unhookWindowsHookEx(r.mouseHook)
		r.mouseHook = 0
	}
	if r.keyboardHook != 0 {
		unhookWindowsHookEx(r.keyboardHook)
		r.keyboardHook = 0
	}

	rec := &Recording{
		Name:      "Recording " + time.Now().Format("2006-01-02 15:04:05"),
		CreatedAt: time.Now(),
		Actions:   r.actions,
	}

	// Set initial window from first action
	if len(r.actions) > 0 {
		rec.InitialWindow = r.actions[0].Element.WindowTitle
		rec.InitialWindowClass = r.actions[0].Element.WindowClass
	}

	logMsg("录制已停止, 动作数=" + itoa(len(r.actions)))
	return rec
}

func (r *Recorder) IsRecording() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.recording
}

func (r *Recorder) addAction(action RecordedAction) {
	now := time.Now()
	if !r.lastTime.IsZero() {
		delay := now.Sub(r.lastTime).Milliseconds()
		if delay > 200 {
			r.actions = append(r.actions, RecordedAction{
				Type:      ActionDelay,
				DelayMs:   delay,
				Timestamp: now,
			})
		}
	}

	action.Timestamp = now
	r.actions = append(r.actions, action)
	r.lastTime = now

	if r.onAction != nil {
		r.onAction(action)
	}
}

func (r *Recorder) flushPendingText() {
	if r.pendingText != "" && r.hasTarget {
		r.addAction(RecordedAction{
			Type:    ActionType_Input,
			Element: r.pendingElement,
			Text:    r.pendingText,
		})
		r.pendingText = ""
		r.hasTarget = false
	}
}

// mouseHookProc - MUST be lightweight. Only captures data and posts a message.
func mouseHookProc(nCode int32, wParam uintptr, lParam uintptr) uintptr {
	if nCode >= 0 && globalRecorder != nil && globalRecorder.recording {
		if wParam == WM_LBUTTONDOWN || wParam == WM_RBUTTONDOWN {
			ms := (*MSLLHOOKSTRUCT)(unsafe.Pointer(lParam))

			// Write to ring buffer (no allocation, no locks)
			idx := mouseWriteIdx % maxPendingEvents
			pendingMouseEvents[idx] = mouseEvent{
				pt:     ms.Pt,
				button: uint32(wParam),
			}
			mouseWriteIdx++

			// Post message to main window for deferred processing
			if mainWnd != 0 {
				postMessage(syscall.Handle(mainWnd), WM_HOOK_MOUSE, 0, 0)
			}
		}
	}
	return callNextHookEx(0, nCode, wParam, lParam)
}

// keyboardHookProc - MUST be lightweight.
func keyboardHookProc(nCode int32, wParam uintptr, lParam uintptr) uintptr {
	if nCode >= 0 && globalRecorder != nil && globalRecorder.recording {
		if wParam == 0x0100 { // WM_KEYDOWN
			kb := (*KBDLLHOOKSTRUCT)(unsafe.Pointer(lParam))

			// Write to ring buffer
			idx := keyWriteIdx % maxPendingEvents
			pendingKeyEvents[idx] = keyEvent{
				vkCode: kb.VkCode,
				isDown: true,
			}
			keyWriteIdx++

			// Post message to main window
			if mainWnd != 0 {
				postMessage(syscall.Handle(mainWnd), WM_HOOK_KEYBOARD, 0, 0)
			}
		}
	}
	return callNextHookEx(0, nCode, wParam, lParam)
}

// handleDeferredMouseEvent - called from window proc, safe to do heavy work
func handleDeferredMouseEvent(wParam, lParam uintptr) {
	defer func() {
		if r := recover(); r != nil {
			logMsg("handleDeferredMouseEvent panic recovered")
		}
	}()

	if globalRecorder == nil || !globalRecorder.recording {
		return
	}

	// Process all pending mouse events
	for mouseReadIdx < mouseWriteIdx {
		idx := mouseReadIdx % maxPendingEvents
		evt := pendingMouseEvents[idx]
		mouseReadIdx++

		// Skip our own control window clicks
		clickHwnd := windowFromPoint(evt.pt)
		if clickHwnd != 0 {
			topHwnd := getAncestor(clickHwnd, GA_ROOT)
			if controlWnd != 0 && topHwnd == syscall.Handle(controlWnd) {
				continue
			}
		}

		// Now do the heavy element identification (safe outside hook)
		elemInfo := identifyElement(evt.pt)

		globalRecorder.mu.Lock()

		// Flush pending text before a new click
		globalRecorder.flushPendingText()

		actionType := ActionClick
		if evt.button == WM_RBUTTONDOWN {
			actionType = ActionRightClick
		}

		globalRecorder.addAction(RecordedAction{
			Type:    actionType,
			Element: elemInfo,
		})

		// Auto-insert wait-for-window when clicking a different window
		if actionType == ActionClick && len(globalRecorder.actions) > 1 {
			prevActions := globalRecorder.actions[:len(globalRecorder.actions)-1]
			lastNonDelay := findLastNonDelayAction(prevActions)
			if lastNonDelay != nil && lastNonDelay.Element.WindowTitle != elemInfo.WindowTitle && elemInfo.WindowTitle != "" {
				waitAction := RecordedAction{
					Type:            ActionWaitWindow,
					WaitWindowTitle: elemInfo.WindowTitle,
					WaitWindowClass: elemInfo.WindowClass,
					WaitTimeout:     10000,
					Timestamp:       time.Now(),
				}
				insertIdx := len(globalRecorder.actions) - 1
				if insertIdx > 0 && globalRecorder.actions[insertIdx-1].Type == ActionDelay {
					insertIdx--
				}
				actions := make([]RecordedAction, 0, len(globalRecorder.actions)+1)
				actions = append(actions, globalRecorder.actions[:insertIdx]...)
				actions = append(actions, waitAction)
				actions = append(actions, globalRecorder.actions[insertIdx:]...)
				globalRecorder.actions = actions
			}
		}
		globalRecorder.mu.Unlock()
	}
}

// handleDeferredKeyboardEvent - called from window proc
func handleDeferredKeyboardEvent(wParam, lParam uintptr) {
	defer func() {
		if r := recover(); r != nil {
			logMsg("handleDeferredKeyboardEvent panic recovered")
		}
	}()

	if globalRecorder == nil || !globalRecorder.recording {
		return
	}

	for keyReadIdx < keyWriteIdx {
		idx := keyReadIdx % maxPendingEvents
		evt := pendingKeyEvents[idx]
		keyReadIdx++

		globalRecorder.mu.Lock()

		focusedHwnd := getForegroundWindow()
		if focusedHwnd != 0 {
			switch evt.vkCode {
			case VK_RETURN, VK_TAB, VK_ESCAPE, VK_BACK:
				globalRecorder.flushPendingText()
				topHwnd := getAncestor(focusedHwnd, GA_ROOT)
				elemInfo := ElementInfo{
					WindowTitle: getWindowText(topHwnd),
					WindowClass: getClassName(topHwnd),
				}
				globalRecorder.addAction(RecordedAction{
					Type:    ActionKeyPress,
					Element: elemInfo,
					VKey:    evt.vkCode,
				})
			default:
				if evt.vkCode >= 0x20 && evt.vkCode <= 0x7E {
					ch := vkToChar(evt.vkCode)
					if ch != 0 {
						if !globalRecorder.hasTarget {
							pt := getCursorPos()
							globalRecorder.pendingElement = identifyElement(pt)
							globalRecorder.hasTarget = true
						}
						globalRecorder.pendingText += string(rune(ch))
					}
				}
			}
		}
		globalRecorder.mu.Unlock()
	}
}

// identifyElement identifies the UI element at the given screen position
func identifyElement(pt POINT) (info ElementInfo) {
	defer func() {
		if r := recover(); r != nil {
			logMsg("identifyElement panic recovered")
		}
	}()

	info = ElementInfo{
		AbsX: pt.X,
		AbsY: pt.Y,
	}

	hwnd := windowFromPoint(pt)
	if hwnd == 0 {
		return info
	}

	// Get the Win32 control ID
	info.DlgCtrlId = getDlgCtrlID(hwnd)

	// Get top-level window info
	topHwnd := getAncestor(hwnd, GA_ROOT)
	if topHwnd != 0 {
		info.WindowTitle = getWindowText(topHwnd)
		info.WindowClass = getClassName(topHwnd)
	}

	// Try UI Automation for richer identification (safe here - we're in message handler, not hook)
	elem := uiaElementFromHandle(hwnd)
	if elem != nil {
		automationId := elemGetAutomationId(elem)
		name := elemGetName(elem)
		className := elemGetClassName(elem)
		controlType := elemGetControlType(elem)

		if automationId != "" {
			info.AutomationId = automationId
		}
		if name != "" {
			info.Name = name
		}
		if className != "" {
			info.ClassName = className
		}
		if controlType != 0 {
			info.ControlType = controlType
			info.ControlTypeS = controlTypeToString(controlType)
		}

		winRect := getWindowRect(hwnd)
		if winRect.Right > winRect.Left && winRect.Bottom > winRect.Top {
			w := float64(winRect.Right - winRect.Left)
			h := float64(winRect.Bottom - winRect.Top)
			info.RelX = float64(pt.X-winRect.Left) / w
			info.RelY = float64(pt.Y-winRect.Top) / h
		}

		elemRelease(elem)
	} else {
		// Fallback: use Win32 API for basic info
		info.ClassName = getClassName(hwnd)
		info.Name = getWindowText(hwnd)

		winRect := getWindowRect(hwnd)
		if winRect.Right > winRect.Left && winRect.Bottom > winRect.Top {
			w := float64(winRect.Right - winRect.Left)
			h := float64(winRect.Bottom - winRect.Top)
			info.RelX = float64(pt.X-winRect.Left) / w
			info.RelY = float64(pt.Y-winRect.Top) / h
		}
	}

	return info
}

func vkToChar(vk uint32) rune {
	shift := (getKeyState(VK_SHIFT) & 0x8000) != 0

	if vk >= 'A' && vk <= 'Z' {
		if shift {
			return rune(vk)
		}
		return rune(vk + 32)
	}
	if vk >= '0' && vk <= '9' {
		if shift {
			shiftNums := []rune{')', '!', '@', '#', '$', '%', '^', '&', '*', '('}
			return shiftNums[vk-'0']
		}
		return rune(vk)
	}
	switch vk {
	case 0xBA:
		if shift {
			return ':'
		}
		return ';'
	case 0xBB:
		if shift {
			return '+'
		}
		return '='
	case 0xBC:
		if shift {
			return '<'
		}
		return ','
	case 0xBD:
		if shift {
			return '_'
		}
		return '-'
	case 0xBE:
		if shift {
			return '>'
		}
		return '.'
	case 0xBF:
		if shift {
			return '?'
		}
		return '/'
	case 0xC0:
		if shift {
			return '~'
		}
		return '`'
	case 0xDB:
		if shift {
			return '{'
		}
		return '['
	case 0xDC:
		if shift {
			return '|'
		}
		return '\\'
	case 0xDD:
		if shift {
			return '}'
		}
		return ']'
	case 0xDE:
		if shift {
			return '"'
		}
		return '\''
	case 0x20:
		return ' '
	}
	return 0
}

func getKeyState(vk int32) uint16 {
	ret, _, _ := procGetKeyState.Call(uintptr(vk))
	return uint16(ret)
}

func findLastNonDelayAction(actions []RecordedAction) *RecordedAction {
	for i := len(actions) - 1; i >= 0; i-- {
		if actions[i].Type != ActionDelay {
			return &actions[i]
		}
	}
	return nil
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := false
	if n < 0 {
		neg = true
		n = -n
	}
	buf := [20]byte{}
	i := len(buf) - 1
	for n > 0 {
		buf[i] = byte('0' + n%10)
		n /= 10
		i--
	}
	if neg {
		buf[i] = '-'
		i--
	}
	return string(buf[i+1:])
}
