package main

import (
	"syscall"
	"unsafe"
)

// UI Automation GUIDs
var (
	CLSID_CUIAutomation = GUID{0xFF48DBA4, 0x60EF, 0x4201, [8]byte{0xAA, 0x87, 0x54, 0x10, 0x3E, 0xEF, 0x59, 0x4E}}
	IID_IUIAutomation   = GUID{0x30CBE57D, 0xD9D0, 0x452A, [8]byte{0xAB, 0x13, 0x7A, 0xC5, 0xAC, 0x48, 0x25, 0xEE}}
)

// UI Automation property IDs
const (
	UIA_AutomationIdPropertyId = 30011
	UIA_NamePropertyId         = 30005
	UIA_ClassNamePropertyId    = 30012
	UIA_ControlTypePropertyId  = 30003
	UIA_RuntimeIdPropertyId    = 30000
	UIA_BoundingRectanglePropertyId = 30001
	UIA_NativeWindowHandlePropertyId = 30020
	UIA_ProcessIdPropertyId    = 30002
	UIA_IsEnabledPropertyId    = 30010
	UIA_HasKeyboardFocusPropertyId = 30008
)

// Control type IDs
const (
	UIA_ButtonControlTypeId    = 50000
	UIA_EditControlTypeId      = 50004
	UIA_TextControlTypeId      = 50020
	UIA_ListItemControlTypeId  = 50007
	UIA_ListControlTypeId      = 50008
	UIA_ComboBoxControlTypeId  = 50003
	UIA_CheckBoxControlTypeId  = 50002
	UIA_RadioButtonControlTypeId = 50013
	UIA_TabItemControlTypeId   = 50019
	UIA_MenuItemControlTypeId  = 50011
	UIA_TreeItemControlTypeId  = 50023
	UIA_WindowControlTypeId    = 50032
	UIA_PaneControlTypeId      = 50033
)

// Tree scope
const (
	TreeScope_Element    = 0x1
	TreeScope_Children   = 0x2
	TreeScope_Subtree    = 0x7
	TreeScope_Descendants = 0x4
)

// Property condition flags
const (
	PropertyConditionFlags_None = 0
)

// VARIANT type
type VARIANT struct {
	VT   uint16
	_    [6]byte
	Val  [16]byte
}

const (
	VT_EMPTY = 0
	VT_I4    = 3
	VT_BSTR  = 8
	VT_BOOL  = 11
)

// IUIAutomation vtable
type IUIAutomationVtbl struct {
	QueryInterface              uintptr
	AddRef                      uintptr
	Release                     uintptr
	CompareElements             uintptr
	CompareRuntimeIds           uintptr
	GetRootElement              uintptr
	ElementFromHandle           uintptr
	ElementFromPoint            uintptr
	GetFocusedElement           uintptr
	GetRootElementBuildCache    uintptr
	ElementFromHandleBuildCache uintptr
	ElementFromPointBuildCache  uintptr
	GetFocusedElementBuildCache uintptr
	CreateTreeWalker            uintptr
	ControlViewWalker           uintptr
	ContentViewWalker           uintptr
	RawViewWalker               uintptr
	RawViewCondition            uintptr
	ControlViewCondition        uintptr
	ContentViewCondition        uintptr
	CreateCacheRequest          uintptr
	CreateTrueCondition         uintptr
	CreateFalseCondition        uintptr
	CreatePropertyCondition     uintptr
	CreatePropertyConditionEx   uintptr
	CreateAndCondition          uintptr
	CreateAndConditionFromArray uintptr
	CreateOrCondition           uintptr
	CreateOrConditionFromArray  uintptr
	CreateNotCondition          uintptr
}

type IUIAutomation struct {
	Vtbl *IUIAutomationVtbl
}

// IUIAutomationElement vtable
type IUIAutomationElementVtbl struct {
	QueryInterface              uintptr
	AddRef                      uintptr
	Release                     uintptr
	SetFocus                    uintptr
	GetRuntimeId                uintptr
	FindFirst                   uintptr
	FindAll                     uintptr
	FindFirstBuildCache         uintptr
	FindAllBuildCache           uintptr
	BuildUpdatedCache           uintptr
	GetCurrentPropertyValue     uintptr
	GetCurrentPropertyValueEx   uintptr
	GetCachedPropertyValue      uintptr
	GetCachedPropertyValueEx    uintptr
	GetCurrentPatternAs         uintptr
	GetCachedPatternAs          uintptr
	GetCurrentPattern           uintptr
	GetCachedPattern            uintptr
	GetCachedParent             uintptr
	GetCachedChildren           uintptr
	CurrentProcessId            uintptr
	CurrentControlType          uintptr
	CurrentLocalizedControlType uintptr
	CurrentName                 uintptr
	CurrentAcceleratorKey       uintptr
	CurrentAccessKey            uintptr
	CurrentHasKeyboardFocus     uintptr
	CurrentIsKeyboardFocusable  uintptr
	CurrentIsEnabled            uintptr
	CurrentAutomationId         uintptr
	CurrentClassName            uintptr
}

type IUIAutomationElement struct {
	Vtbl *IUIAutomationElementVtbl
}

// IUIAutomationCondition vtable
type IUIAutomationConditionVtbl struct {
	QueryInterface uintptr
	AddRef         uintptr
	Release        uintptr
}

type IUIAutomationCondition struct {
	Vtbl *IUIAutomationConditionVtbl
}

// IUIAutomationElementArray
type IUIAutomationElementArrayVtbl struct {
	QueryInterface uintptr
	AddRef         uintptr
	Release        uintptr
	Length         uintptr
	GetElement     uintptr
}

type IUIAutomationElementArray struct {
	Vtbl *IUIAutomationElementArrayVtbl
}

// IUIAutomationTreeWalker
type IUIAutomationTreeWalkerVtbl struct {
	QueryInterface                 uintptr
	AddRef                         uintptr
	Release                        uintptr
	GetParentElement               uintptr
	GetFirstChildElement           uintptr
	GetLastChildElement            uintptr
	GetNextSiblingElement          uintptr
	GetPreviousSiblingElement      uintptr
	NormalizeElement               uintptr
	GetParentElementBuildCache     uintptr
	GetFirstChildElementBuildCache uintptr
	GetLastChildElementBuildCache  uintptr
	GetNextSiblingElementBuildCache uintptr
	GetPreviousSiblingElementBuildCache uintptr
	NormalizeElementBuildCache     uintptr
	Condition                      uintptr
}

type IUIAutomationTreeWalker struct {
	Vtbl *IUIAutomationTreeWalkerVtbl
}

// Global UIA instance
var uiaClient *IUIAutomation

func initUIAutomation() error {
	// Use STA (apartment threaded) since we're on the message loop thread
	// and UI Automation requires STA for proper COM marshaling
	hr, _, _ := procCoInitializeEx.Call(0, COINIT_APARTMENTTHREADED)
	if hr != 0 && hr != 1 && hr != 0x80010106 { // S_OK, S_FALSE, or RPC_E_CHANGED_MODE
		// If STA fails, try MTA as last resort
		hr, _, _ = procCoInitializeEx.Call(0, COINIT_MULTITHREADED)
		if hr != 0 && hr != 1 {
			return syscall.Errno(hr)
		}
	}

	var pAutomation *IUIAutomation
	hr, _, _ = procCoCreateInstance.Call(
		uintptr(unsafe.Pointer(&CLSID_CUIAutomation)),
		0,
		CLSCTX_ALL,
		uintptr(unsafe.Pointer(&IID_IUIAutomation)),
		uintptr(unsafe.Pointer(&pAutomation)),
	)
	if hr != 0 {
		return syscall.Errno(hr)
	}
	uiaClient = pAutomation
	return nil
}

func uiaRelease() {
	if uiaClient != nil {
		syscall.SyscallN(uiaClient.Vtbl.Release, uintptr(unsafe.Pointer(uiaClient)))
		uiaClient = nil
	}
	procCoUninitialize.Call()
}

func uiaElementFromPoint(pt POINT) *IUIAutomationElement {
	if uiaClient == nil {
		return nil
	}
	var elem *IUIAutomationElement
	// ElementFromPoint takes a POINT struct by value (as two int32s packed into one parameter on x86, or as a struct on x64)
	type pointArg struct {
		X, Y float64
	}
	pa := pointArg{float64(pt.X), float64(pt.Y)}
	hr, _, _ := syscall.SyscallN(uiaClient.Vtbl.ElementFromPoint,
		uintptr(unsafe.Pointer(uiaClient)),
		*(*uintptr)(unsafe.Pointer(&pa)),
		*(*uintptr)(unsafe.Pointer(uintptr(unsafe.Pointer(&pa)) + unsafe.Sizeof(uintptr(0)))),
		uintptr(unsafe.Pointer(&elem)),
	)
	if hr != 0 || elem == nil {
		return nil
	}
	return elem
}

func uiaElementFromHandle(hwnd syscall.Handle) *IUIAutomationElement {
	if uiaClient == nil || uiaClient.Vtbl == nil {
		return nil
	}
	var elem *IUIAutomationElement
	hr, _, _ := syscall.SyscallN(uiaClient.Vtbl.ElementFromHandle,
		uintptr(unsafe.Pointer(uiaClient)),
		uintptr(hwnd),
		uintptr(unsafe.Pointer(&elem)),
	)
	if hr != 0 || elem == nil {
		return nil
	}
	return elem
}

func uiaGetRootElement() *IUIAutomationElement {
	if uiaClient == nil {
		return nil
	}
	var elem *IUIAutomationElement
	hr, _, _ := syscall.SyscallN(uiaClient.Vtbl.GetRootElement,
		uintptr(unsafe.Pointer(uiaClient)),
		uintptr(unsafe.Pointer(&elem)),
	)
	if hr != 0 || elem == nil {
		return nil
	}
	return elem
}

func uiaCreatePropertyCondition(propertyId int32, value VARIANT) *IUIAutomationCondition {
	if uiaClient == nil {
		return nil
	}
	var cond *IUIAutomationCondition
	// On x64, VARIANT (16 bytes) is passed by hidden pointer in the ABI
	hr, _, _ := syscall.SyscallN(uiaClient.Vtbl.CreatePropertyCondition,
		uintptr(unsafe.Pointer(uiaClient)),
		uintptr(propertyId),
		uintptr(unsafe.Pointer(&value)),
		uintptr(unsafe.Pointer(&cond)),
	)
	if hr != 0 {
		return nil
	}
	return cond
}

func uiaCreateTrueCondition() *IUIAutomationCondition {
	if uiaClient == nil {
		return nil
	}
	var cond *IUIAutomationCondition
	syscall.SyscallN(uiaClient.Vtbl.CreateTrueCondition,
		uintptr(unsafe.Pointer(uiaClient)),
		uintptr(unsafe.Pointer(&cond)),
	)
	return cond
}

func uiaCreateAndCondition(c1, c2 *IUIAutomationCondition) *IUIAutomationCondition {
	if uiaClient == nil {
		return nil
	}
	var cond *IUIAutomationCondition
	syscall.SyscallN(uiaClient.Vtbl.CreateAndCondition,
		uintptr(unsafe.Pointer(uiaClient)),
		uintptr(unsafe.Pointer(c1)),
		uintptr(unsafe.Pointer(c2)),
		uintptr(unsafe.Pointer(&cond)),
	)
	return cond
}

// Element methods
func elemRelease(elem *IUIAutomationElement) {
	if elem != nil {
		syscall.SyscallN(elem.Vtbl.Release, uintptr(unsafe.Pointer(elem)))
	}
}

func elemGetCurrentPropertyValue(elem *IUIAutomationElement, propertyId int32) VARIANT {
	var val VARIANT
	if elem == nil {
		return val
	}
	hr, _, _ := syscall.SyscallN(elem.Vtbl.GetCurrentPropertyValue,
		uintptr(unsafe.Pointer(elem)),
		uintptr(propertyId),
		uintptr(unsafe.Pointer(&val)),
	)
	if hr != 0 {
		// Failed - return empty variant
		val.VT = VT_EMPTY
	}
	return val
}

func elemGetName(elem *IUIAutomationElement) string {
	if elem == nil {
		return ""
	}
	val := elemGetCurrentPropertyValue(elem, UIA_NamePropertyId)
	if val.VT == VT_BSTR {
		bstr := *(*uintptr)(unsafe.Pointer(&val.Val[0]))
		if bstr == 0 {
			return ""
		}
		// Read BSTR length prefix and string
		s := bstrToString(bstr)
		procSysFreeString.Call(bstr)
		return s
	}
	return ""
}

func elemGetAutomationId(elem *IUIAutomationElement) string {
	if elem == nil {
		return ""
	}
	val := elemGetCurrentPropertyValue(elem, UIA_AutomationIdPropertyId)
	if val.VT == VT_BSTR {
		bstr := *(*uintptr)(unsafe.Pointer(&val.Val[0]))
		if bstr == 0 {
			return ""
		}
		s := bstrToString(bstr)
		procSysFreeString.Call(bstr)
		return s
	}
	return ""
}

func elemGetClassName(elem *IUIAutomationElement) string {
	if elem == nil {
		return ""
	}
	val := elemGetCurrentPropertyValue(elem, UIA_ClassNamePropertyId)
	if val.VT == VT_BSTR {
		bstr := *(*uintptr)(unsafe.Pointer(&val.Val[0]))
		if bstr == 0 {
			return ""
		}
		s := bstrToString(bstr)
		procSysFreeString.Call(bstr)
		return s
	}
	return ""
}

func elemGetControlType(elem *IUIAutomationElement) int32 {
	if elem == nil {
		return 0
	}
	val := elemGetCurrentPropertyValue(elem, UIA_ControlTypePropertyId)
	if val.VT == VT_I4 {
		return *(*int32)(unsafe.Pointer(&val.Val[0]))
	}
	return 0
}

func elemGetNativeWindowHandle(elem *IUIAutomationElement) syscall.Handle {
	if elem == nil {
		return 0
	}
	val := elemGetCurrentPropertyValue(elem, UIA_NativeWindowHandlePropertyId)
	if val.VT == VT_I4 {
		return syscall.Handle(*(*int32)(unsafe.Pointer(&val.Val[0])))
	}
	return 0
}

func elemGetProcessId(elem *IUIAutomationElement) int32 {
	if elem == nil {
		return 0
	}
	val := elemGetCurrentPropertyValue(elem, UIA_ProcessIdPropertyId)
	if val.VT == VT_I4 {
		return *(*int32)(unsafe.Pointer(&val.Val[0]))
	}
	return 0
}

func elemGetBoundingRectangle(elem *IUIAutomationElement) RECT {
	if elem == nil {
		return RECT{}
	}
	_ = elemGetCurrentPropertyValue(elem, UIA_BoundingRectanglePropertyId)
	return RECT{}
}

func elemFindFirst(elem *IUIAutomationElement, scope int32, condition *IUIAutomationCondition) *IUIAutomationElement {
	if elem == nil || condition == nil {
		return nil
	}
	var found *IUIAutomationElement
	hr, _, _ := syscall.SyscallN(elem.Vtbl.FindFirst,
		uintptr(unsafe.Pointer(elem)),
		uintptr(scope),
		uintptr(unsafe.Pointer(condition)),
		uintptr(unsafe.Pointer(&found)),
	)
	if hr != 0 || found == nil {
		return nil
	}
	return found
}

func elemFindAll(elem *IUIAutomationElement, scope int32, condition *IUIAutomationCondition) *IUIAutomationElementArray {
	if elem == nil || condition == nil {
		return nil
	}
	var arr *IUIAutomationElementArray
	hr, _, _ := syscall.SyscallN(elem.Vtbl.FindAll,
		uintptr(unsafe.Pointer(elem)),
		uintptr(scope),
		uintptr(unsafe.Pointer(condition)),
		uintptr(unsafe.Pointer(&arr)),
	)
	if hr != 0 || arr == nil {
		return nil
	}
	return arr
}

// Element array methods
func elemArrayRelease(arr *IUIAutomationElementArray) {
	if arr != nil {
		syscall.SyscallN(arr.Vtbl.Release, uintptr(unsafe.Pointer(arr)))
	}
}

func elemArrayLength(arr *IUIAutomationElementArray) int32 {
	if arr == nil {
		return 0
	}
	var length int32
	syscall.SyscallN(arr.Vtbl.Length,
		uintptr(unsafe.Pointer(arr)),
		uintptr(unsafe.Pointer(&length)),
	)
	return length
}

func elemArrayGetElement(arr *IUIAutomationElementArray, index int32) *IUIAutomationElement {
	if arr == nil {
		return nil
	}
	var elem *IUIAutomationElement
	syscall.SyscallN(arr.Vtbl.GetElement,
		uintptr(unsafe.Pointer(arr)),
		uintptr(index),
		uintptr(unsafe.Pointer(&elem)),
	)
	return elem
}

// Condition release
func condRelease(cond *IUIAutomationCondition) {
	if cond != nil {
		syscall.SyscallN(cond.Vtbl.Release, uintptr(unsafe.Pointer(cond)))
	}
}

// TreeWalker
func uiaGetControlViewWalker() *IUIAutomationTreeWalker {
	if uiaClient == nil {
		return nil
	}
	var walker *IUIAutomationTreeWalker
	syscall.SyscallN(uiaClient.Vtbl.ControlViewWalker,
		uintptr(unsafe.Pointer(uiaClient)),
		uintptr(unsafe.Pointer(&walker)),
	)
	return walker
}

func walkerRelease(walker *IUIAutomationTreeWalker) {
	if walker != nil {
		syscall.SyscallN(walker.Vtbl.Release, uintptr(unsafe.Pointer(walker)))
	}
}

func walkerGetParent(walker *IUIAutomationTreeWalker, elem *IUIAutomationElement) *IUIAutomationElement {
	if walker == nil || elem == nil {
		return nil
	}
	var parent *IUIAutomationElement
	syscall.SyscallN(walker.Vtbl.GetParentElement,
		uintptr(unsafe.Pointer(walker)),
		uintptr(unsafe.Pointer(elem)),
		uintptr(unsafe.Pointer(&parent)),
	)
	return parent
}

// BSTR helper
func bstrToString(bstr uintptr) string {
	if bstr == 0 || bstr < 8 {
		return ""
	}
	// BSTR has a 4-byte length prefix before the string data
	length := *(*uint32)(unsafe.Pointer(bstr - 4))
	if length == 0 || length > 65536 {
		return ""
	}
	charCount := length / 2
	slice := make([]uint16, charCount)
	for i := uint32(0); i < charCount; i++ {
		slice[i] = *(*uint16)(unsafe.Pointer(bstr + uintptr(i*2)))
	}
	return syscall.UTF16ToString(slice)
}

// Create VARIANT helpers
func variantInt32(val int32) VARIANT {
	var v VARIANT
	v.VT = VT_I4
	*(*int32)(unsafe.Pointer(&v.Val[0])) = val
	return v
}

func variantBSTR(s string) VARIANT {
	var v VARIANT
	v.VT = VT_BSTR
	// Allocate a proper BSTR using SysAllocString
	utf16 := utf16PtrFromString(s)
	bstr, _, _ := procSysAllocString.Call(uintptr(unsafe.Pointer(utf16)))
	*(*uintptr)(unsafe.Pointer(&v.Val[0])) = bstr
	return v
}

// freeVariantBSTR frees a BSTR variant created by variantBSTR
func freeVariantBSTR(v *VARIANT) {
	if v.VT == VT_BSTR {
		bstr := *(*uintptr)(unsafe.Pointer(&v.Val[0]))
		if bstr != 0 {
			procSysFreeString.Call(bstr)
		}
		v.VT = VT_EMPTY
	}
}

// Control type to string
func controlTypeToString(ct int32) string {
	switch ct {
	case UIA_ButtonControlTypeId:
		return "Button"
	case UIA_EditControlTypeId:
		return "Edit"
	case UIA_TextControlTypeId:
		return "Text"
	case UIA_ListItemControlTypeId:
		return "ListItem"
	case UIA_ListControlTypeId:
		return "List"
	case UIA_ComboBoxControlTypeId:
		return "ComboBox"
	case UIA_CheckBoxControlTypeId:
		return "CheckBox"
	case UIA_RadioButtonControlTypeId:
		return "RadioButton"
	case UIA_TabItemControlTypeId:
		return "TabItem"
	case UIA_MenuItemControlTypeId:
		return "MenuItem"
	case UIA_TreeItemControlTypeId:
		return "TreeItem"
	case UIA_WindowControlTypeId:
		return "Window"
	case UIA_PaneControlTypeId:
		return "Pane"
	default:
		return "Unknown"
	}
}
