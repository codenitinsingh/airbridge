//go:build windows

package clipboard

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"image"
	"image/color"
	"image/png"
	"sync"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"
)

const (
	cfDIB         = 8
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
	globalSize       = kernel32.NewProc("GlobalSize")
)

type Guard struct {
	mu           sync.Mutex
	lastTextHash string
	lastImgHash  string
}

func hashBytes(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// MarkApplied records an incoming remote clipboard text so the local watcher does not echo it back.
func (g *Guard) MarkApplied(text string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.lastTextHash = hashBytes([]byte(text))
}

// MarkAppliedImage records an incoming remote PNG image hash to prevent echo loops.
func (g *Guard) MarkAppliedImage(pngBytes []byte) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.lastImgHash = hashBytes(pngBytes)
}

// ShouldBroadcast returns true only if text differs from the last known clipboard hash.
func (g *Guard) ShouldBroadcast(text string) bool {
	if text == "" {
		return false
	}
	h := hashBytes([]byte(text))
	g.mu.Lock()
	defer g.mu.Unlock()
	if h == g.lastTextHash {
		return false
	}
	g.lastTextHash = h
	return true
}

// ShouldBroadcastImage returns true only if PNG bytes differ from the last known image hash.
func (g *Guard) ShouldBroadcastImage(pngBytes []byte) bool {
	if len(pngBytes) == 0 {
		return false
	}
	h := hashBytes(pngBytes)
	g.mu.Lock()
	defer g.mu.Unlock()
	if h == g.lastImgHash {
		return false
	}
	g.lastImgHash = h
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

// ReadImagePNG reads CF_DIB from the Windows clipboard and encodes it as PNG bytes.
func ReadImagePNG() ([]byte, error) {
	r, _, err := openClipboard.Call(0)
	if r == 0 {
		return nil, err
	}
	defer closeClipboard.Call()

	h, _, _ := getClipboardData.Call(cfDIB)
	if h == 0 {
		return nil, nil
	}
	sz, _, _ := globalSize.Call(h)
	if sz < 40 || sz > 32*1024*1024 {
		return nil, nil
	}
	ptr, _, _ := globalLock.Call(h)
	if ptr == 0 {
		return nil, nil
	}
	defer globalUnlock.Call(h)

	dib := make([]byte, sz)
	copy(dib, unsafe.Slice((*byte)(unsafe.Pointer(ptr)), sz))
	return dibToPNG(dib)
}

// WriteImagePNG decodes PNG bytes and writes a 32-bit BGRA CF_DIB to the Windows clipboard.
func WriteImagePNG(pngBytes []byte) error {
	dib, err := pngToDIB(pngBytes)
	if err != nil {
		return err
	}
	r, _, err := openClipboard.Call(0)
	if r == 0 {
		return err
	}
	defer closeClipboard.Call()

	emptyClipboard.Call()
	hMem, _, err := globalAlloc.Call(gmemMoveable, uintptr(len(dib)))
	if hMem == 0 {
		return err
	}
	ptr, _, err := globalLock.Call(hMem)
	if ptr == 0 {
		return err
	}
	copy(unsafe.Slice((*byte)(unsafe.Pointer(ptr)), len(dib)), dib)
	globalUnlock.Call(hMem)

	res, _, err := setClipboardData.Call(cfDIB, hMem)
	if res == 0 {
		return err
	}
	return nil
}

func dibToPNG(dib []byte) ([]byte, error) {
	if len(dib) < 40 {
		return nil, errors.New("invalid DIB header")
	}
	hdrSize := int(binary.LittleEndian.Uint32(dib[0:4]))
	width := int(int32(binary.LittleEndian.Uint32(dib[4:8])))
	heightRaw := int(int32(binary.LittleEndian.Uint32(dib[8:12])))
	bpp := int(binary.LittleEndian.Uint16(dib[14:16]))
	comp := binary.LittleEndian.Uint32(dib[16:20])
	if width <= 0 || heightRaw == 0 || (bpp != 24 && bpp != 32) || (comp != 0 && comp != 3) {
		return nil, errors.New("unsupported DIB format")
	}
	topDown := heightRaw < 0
	height := heightRaw
	if topDown {
		height = -heightRaw
	}
	offset := hdrSize
	if comp == 3 && hdrSize == 40 {
		offset += 12
	}
	stride := ((width*bpp + 31) / 32) * 4
	if offset+stride*height > len(dib) {
		return nil, errors.New("truncated DIB pixels")
	}

	img := image.NewNRGBA(image.Rect(0, 0, width, height))
	bytesPerPx := bpp / 8
	for y := 0; y < height; y++ {
		srcY := y
		if !topDown {
			srcY = height - 1 - y
		}
		rowOff := offset + srcY*stride
		for x := 0; x < width; x++ {
			px := rowOff + x*bytesPerPx
			b, g, r := dib[px], dib[px+1], dib[px+2]
			a := byte(255)
			if bytesPerPx == 4 {
				a = dib[px+3]
				if a == 0 {
					a = 255
				}
			}
			img.SetNRGBA(x, y, color.NRGBA{R: r, G: g, B: b, A: a})
		}
	}
	var out bytes.Buffer
	if err := png.Encode(&out, img); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func pngToDIB(pngBytes []byte) ([]byte, error) {
	img, err := png.Decode(bytes.NewReader(pngBytes))
	if err != nil {
		return nil, err
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	hdrSize := 40
	stride := w * 4
	dib := make([]byte, hdrSize+stride*h)
	binary.LittleEndian.PutUint32(dib[0:4], uint32(hdrSize))
	binary.LittleEndian.PutUint32(dib[4:8], uint32(w))
	binary.LittleEndian.PutUint32(dib[8:12], uint32(h))
	binary.LittleEndian.PutUint16(dib[12:14], 1)
	binary.LittleEndian.PutUint16(dib[14:16], 32)
	binary.LittleEndian.PutUint32(dib[16:20], 0)
	binary.LittleEndian.PutUint32(dib[20:24], uint32(stride*h))

	for y := 0; y < h; y++ {
		dstRow := hdrSize + (h-1-y)*stride
		for x := 0; x < w; x++ {
			c := color.NRGBAModel.Convert(img.At(b.Min.X+x, b.Min.Y+y)).(color.NRGBA)
			px := dstRow + x*4
			dib[px] = c.B
			dib[px+1] = c.G
			dib[px+2] = c.R
			dib[px+3] = c.A
		}
	}
	return dib, nil
}

// Watch polls Windows clipboard safely at low frequency, invoking callbacks for new text or images.
func Watch(stop <-chan struct{}, guard *Guard, onText func(string), onImage func([]byte)) {
	ticker := time.NewTicker(600 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			if txt, err := ReadText(); err == nil && guard.ShouldBroadcast(txt) {
				if onText != nil {
					onText(txt)
				}
			} else if pngBytes, err := ReadImagePNG(); err == nil && guard.ShouldBroadcastImage(pngBytes) {
				if onImage != nil {
					onImage(pngBytes)
				}
			}
		}
	}
}
