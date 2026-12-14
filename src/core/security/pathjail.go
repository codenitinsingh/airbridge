package security

import (
	"errors"
	"path/filepath"
	"strings"
)

var ErrUnsafePath = errors.New("airbridge: unsafe filename blocked by path jail")

// SafeJoin confines an untrusted peer filename strictly inside baseDir.
func SafeJoin(baseDir, untrustedName string) (string, error) {
	if strings.ContainsRune(untrustedName, 0) || strings.TrimSpace(untrustedName) == "" {
		return "", ErrUnsafePath
	}
	normalized := strings.ReplaceAll(untrustedName, "\\", "/")
	cleanBase := filepath.Base(normalized)
	if cleanBase == "." || cleanBase == ".." || cleanBase == "/" {
		return "", ErrUnsafePath
	}

	absBase, err := filepath.Abs(baseDir)
	if err != nil {
		return "", err
	}
	target := filepath.Join(absBase, cleanBase)
	absTarget, err := filepath.Abs(target)
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(absBase, absTarget)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return "", ErrUnsafePath
	}
	return absTarget, nil
}
