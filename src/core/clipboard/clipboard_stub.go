//go:build !windows

package clipboard

import (
	"crypto/sha256"
	"encoding/hex"
	"sync"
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

func (g *Guard) MarkApplied(text string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.lastTextHash = hashBytes([]byte(text))
}

func (g *Guard) MarkAppliedImage(pngBytes []byte) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.lastImgHash = hashBytes(pngBytes)
}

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

func ReadText() (string, error)            { return "", nil }
func WriteText(text string) error          { return nil }
func ReadImagePNG() ([]byte, error)        { return nil, nil }
func WriteImagePNG(pngBytes []byte) error  { return nil }
func Watch(stop <-chan struct{}, g *Guard, onText func(string), onImage func([]byte)) { <-stop }
