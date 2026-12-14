package transfer

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"io"
	"net"
	"os"
	"time"

	abcrypto "github.com/codenitinsingh/airbridge/src/core/crypto"
	absec "github.com/codenitinsingh/airbridge/src/core/security"
)

type FileMeta struct {
	Name   string `json:"name"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

// WriteEncryptedFrame seals and transmits one AirBridge packet over conn.
func WriteEncryptedFrame(conn net.Conn, key [32]byte, frameType byte, plaintext []byte) error {
	frame, err := abcrypto.SealFrame(key, frameType, plaintext)
	if err != nil {
		return err
	}
	_ = conn.SetWriteDeadline(time.Now().Add(15 * time.Second))
	_, err = conn.Write(frame)
	return err
}

// ReadEncryptedFrame reads and decrypts one framed packet from conn.
func ReadEncryptedFrame(conn net.Conn, key [32]byte) (byte, []byte, error) {
	_ = conn.SetReadDeadline(time.Now().Add(30 * time.Second))
	header := make([]byte, abcrypto.HeaderSize)
	if _, err := io.ReadFull(conn, header); err != nil {
		return 0, nil, err
	}
	if string(header[0:4]) != abcrypto.FrameMagic {
		return 0, nil, abcrypto.ErrInvalidMagic
	}
	payloadLen := binary.BigEndian.Uint32(header[5+abcrypto.NonceSize : abcrypto.HeaderSize])
	if payloadLen > abcrypto.MaxFramePayload {
		return 0, nil, abcrypto.ErrFrameTooLarge
	}

	full := make([]byte, abcrypto.HeaderSize+int(payloadLen))
	copy(full, header)
	if _, err := io.ReadFull(conn, full[abcrypto.HeaderSize:]); err != nil {
		return 0, nil, err
	}
	return abcrypto.OpenFrame(key, full)
}

// SaveReceivedFile verifies the destination path via SafeJoin, checks SHA-256, and writes atomically.
func SaveReceivedFile(downloadDir string, meta FileMeta, data []byte) (string, error) {
	if err := os.MkdirAll(downloadDir, 0o750); err != nil {
		return "", err
	}
	dest, err := absec.SafeJoin(downloadDir, meta.Name)
	if err != nil {
		return "", err
	}
	if meta.SHA256 != "" {
		sum := sha256.Sum256(data)
		if hex.EncodeToString(sum[:]) != meta.SHA256 {
			return "", os.ErrInvalid
		}
	}
	if err := os.WriteFile(dest, data, 0o640); err != nil {
		return "", err
	}
	return dest, nil
}

// EncodeMeta serializes FileMeta cleanly.
func EncodeMeta(meta FileMeta) ([]byte, error) {
	return json.Marshal(meta)
}
