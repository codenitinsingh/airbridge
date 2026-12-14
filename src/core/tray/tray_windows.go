//go:build windows

package tray

import (
	"log"
	"os/exec"
	"syscall"
	"unsafe"
)

const (
	nimAdd        = 0x00000000
	nimDelete     = 0x00000002
	nifMessage    = 0x00000001
	nifIcon       = 0x00000002
	nifTip        = 0x00000004
	wmUser        = 0x0400
	wmTrayIcon    = wmUser + 1
	wmRButtonUp   = 0x0205
	wmCommand     = 0x0111
	wmDestroy     = 0x0002
	idiApplication = 32512
	tpmRightButton = 0x0002
	mfString       = 0x0000
	cmdQuit        = 1001
	cmdStatus      = 1002
)

var (
	shell32          = syscall.NewLazyDLL("shell32.dll")
	user32           = syscall.NewLazyDLL("user32.dll")
	kernel32         = syscall.NewLazyDLL("kernel32.dll")
	shellNotifyIcon  = shell32.NewProc("Shell_NotifyIconW")
	registerClassEx  = user32.NewProc("RegisterClassExW")
	createWindowEx   = user32.NewProc("CreateWindowExW")
	defWindowProc    = user32.NewProc("DefWindowProcW")
	getMessage       = user32.NewProc("GetMessageW")
	translateMessage = user32.NewProc("TranslateMessage")
	dispatchMessage  = user32.NewProc("DispatchMessageW")
	postQuitMessage  = user32.NewProc("PostQuitMessage")
	loadIcon         = user32.NewProc("LoadIconW")
	createPopupMenu  = user32.NewProc("CreatePopupMenu")
	appendMenu       = user32.NewProc("AppendMenuW")
	trackPopupMenu   = user32.NewProc("TrackPopupMenu")
	destroyMenu      = user32.NewProc("DestroyMenu")
	getCursorPos     = user32.NewProc("GetCursorPos")
	setForegroundWnd = user32.NewProc("SetForegroundWindow")
	getModuleHandle  = kernel32.NewProc("GetModuleHandleW")
)

type point struct{ x, y int32 }

type notifyIconData struct {
	cbSize           uint32
	hWnd             uintptr
	uID              uint32
	uFlags           uint32
	uCallbackMessage uint32
	hIcon            uintptr
	szTip            [128]uint16
}

type wndClassEx struct {
	cbSize        uint32
	style         uint32
	lpfnWndProc   uintptr
	cbClsExtra    int32
	cbWndExtra    int32
	hInstance     uintptr
	hIcon         uintptr
	hCursor       uintptr
	hbrBackground uintptr
	lpszMenuName  *uint16
	lpszClassName *uint16
	hIconSm       uintptr
}

type msg struct {
	hwnd    uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	pt      point
}

// Run starts a zero-bloat Win32 system tray icon loop and blocks until Quit is clicked or stop closes.
func Run(stop chan struct{}, onStatus func()) {
	className, _ := syscall.UTF16PtrFromString("AirBridgeTrayClass")
	hInst, _, _ := getModuleHandle.Call(0)
	hIcon, _, _ := loadIcon.Call(0, idiApplication)

	var hwnd uintptr
	wndProc := syscall.NewCallback(func(w uintptr, message uint32, wParam, lParam uintptr) uintptr {
		switch message {
		case wmTrayIcon:
			if lParam == wmRButtonUp {
				var pt point
				getCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
				menu, _, _ := createPopupMenu.Call()
				s1, _ := syscall.UTF16PtrFromString("AirBridge: Running (127.0.0.1:47778)")
				s2, _ := syscall.UTF16PtrFromString("Quit AirBridge")
				appendMenu.Call(menu, mfString, cmdStatus, uintptr(unsafe.Pointer(s1)))
				appendMenu.Call(menu, mfString, cmdQuit, uintptr(unsafe.Pointer(s2)))
				setForegroundWnd.Call(w)
				trackPopupMenu.Call(menu, tpmRightButton, uintptr(pt.x), uintptr(pt.y), 0, w, 0)
				destroyMenu.Call(menu)
			}
		case wmCommand:
			switch wParam & 0xffff {
			case cmdStatus:
				_ = exec.Command("rundll32", "url.dll,FileProtocolHandler", "http://127.0.0.1:47778/").Start()
				if onStatus != nil {
					onStatus()
				}
			case cmdQuit:
				postQuitMessage.Call(0)
			}
		case wmDestroy:
			postQuitMessage.Call(0)
		default:
			r, _, _ := defWindowProc.Call(w, uintptr(message), wParam, lParam)
			return r
		}
		return 0
	})

	wc := wndClassEx{
		cbSize:        uint32(unsafe.Sizeof(wndClassEx{})),
		lpfnWndProc:   wndProc,
		hInstance:     hInst,
		lpszClassName: className,
	}
	registerClassEx.Call(uintptr(unsafe.Pointer(&wc)))

	hwnd, _, _ = createWindowEx.Call(0, uintptr(unsafe.Pointer(className)), uintptr(unsafe.Pointer(className)), 0, 0, 0, 0, 0, 0, 0, hInst, 0)
	if hwnd == 0 {
		log.Println("tray: headless fallback active")
		<-stop
		return
	}

	var nid notifyIconData
	nid.cbSize = uint32(unsafe.Sizeof(nid))
	nid.hWnd = hwnd
	nid.uID = 1
	nid.uFlags = nifMessage | nifIcon | nifTip
	nid.uCallbackMessage = wmTrayIcon
	nid.hIcon = hIcon
	tip, _ := syscall.UTF16FromString("AirBridge — Zero-Bloat LAN Sync")
	copy(nid.szTip[:], tip)

	shellNotifyIcon.Call(nimAdd, uintptr(unsafe.Pointer(&nid)))
	defer shellNotifyIcon.Call(nimDelete, uintptr(unsafe.Pointer(&nid)))

	var m msg
	for {
		ret, _, _ := getMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(ret) <= 0 {
			break
		}
		translateMessage.Call(uintptr(unsafe.Pointer(&m)))
		dispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
	}
	close(stop)
}
