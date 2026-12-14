//go:build !windows

package clipboard

import (
	"crypto/sha256"
	"encoding/hex"
	"sync"
)

type Guard struct {
	mu       sync.Mutex
	lastHash string
}

func hashText(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func (g *Guard) MarkApplied(text string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.lastHash = hashText(text)
}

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

func ReadText() (string, error)               { return "", nil }
func WriteText(text string) error             { return nil }
func Watch(stop <-chan struct{}, g *Guard, fn func(string)) { <-stop }
