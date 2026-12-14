//go:build windows

package clipboard

import (
	"crypto/sha256"
	"encoding/hex"
	"sync"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"
)

const (
	cfUnicodeText = 13
	gmemMoveable  = 0x0002
)

var (
	user32           = syscall.NewLazyDLL("user32.dll")
	kernel32         = syscall.NewLazyDLL("kernel32.dll")
	openClipboard    = user32.NewProc("OpenClipboard")
	closeClipboard   = user32.NewProc("CloseClipboard")
	emptyClipboard   = user32.NewProc("EmptyClipboard")
	getClipboardData = user32.NewProc("GetClipboardData")
	setClipboardData = user32.NewProc("SetClipboardData")
	globalAlloc      = kernel32.NewProc("GlobalAlloc")
	globalLock       = kernel32.NewProc("GlobalLock")
	globalUnlock     = kernel32.NewProc("GlobalUnlock")
)

type Guard struct {
	mu       sync.Mutex
	lastHash string
}

func hashText(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

// MarkApplied records an incoming remote clipboard value so the local watcher does not echo it back.
func (g *Guard) MarkApplied(text string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.lastHash = hashText(text)
}

// ShouldBroadcast returns true only if text differs from the last known clipboard hash.
func (g *Guard) ShouldBroadcast(text string) bool {
	if text == "" {
		return false
	}
	h := hashText(text)
	g.mu.Lock()
	defer g.mu.Unlock()
	if h == g.lastHash {
		return false
	}
	g.lastHash = h
	return true
}

func ReadText() (string, error) {
	r, _, err := openClipboard.Call(0)
	if r == 0 {
		return "", err
	}
	defer closeClipboard.Call()

	h, _, _ := getClipboardData.Call(cfUnicodeText)
	if h == 0 {
		return "", nil
	}
	ptr, _, _ := globalLock.Call(h)
	if ptr == 0 {
		return "", nil
	}
	defer globalUnlock.Call(h)

	u16 := make([]uint16, 0, 256)
	for i := uintptr(0); ; i += 2 {
		ch := *(*uint16)(unsafe.Pointer(ptr + i))
		if ch == 0 {
			break
		}
		u16 = append(u16, ch)
		if len(u16) > 1024*1024 {
			break
		}
	}
	return string(utf16.Decode(u16)), nil
}

func WriteText(text string) error {
	u16 := utf16.Encode([]rune(text + "\x00"))
	bytesLen := uintptr(len(u16) * 2)

	r, _, err := openClipboard.Call(0)
	if r == 0 {
		return err
	}
	defer closeClipboard.Call()

	emptyClipboard.Call()
	hMem, _, err := globalAlloc.Call(gmemMoveable, bytesLen)
	if hMem == 0 {
		return err
	}
	ptr, _, err := globalLock.Call(hMem)
	if ptr == 0 {
		return err
	}
	dst := unsafe.Slice((*uint16)(unsafe.Pointer(ptr)), len(u16))
	copy(dst, u16)
	globalUnlock.Call(hMem)

	res, _, err := setClipboardData.Call(cfUnicodeText, hMem)
	if res == 0 {
		return err
	}
	return nil
}

// Watch polls Windows clipboard safely at low frequency when active, invoking onChange for new text.
func Watch(stop <-chan struct{}, guard *Guard, onChange func(string)) {
	ticker := time.NewTicker(600 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			if txt, err := ReadText(); err == nil && guard.ShouldBroadcast(txt) {
				onChange(txt)
			}
		}
	}
}
