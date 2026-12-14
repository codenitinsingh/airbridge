package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"io"
)

const (
	FrameMagic        = "AB01"
	NonceSize         = 12
	HeaderSize        = 4 + 1 + NonceSize + 4 // Magic(4) + Type(1) + IV(12) + Len(4)
	MaxFramePayload   = 16 * 1024 * 1024      // 16 MiB
	TypeClipText byte = 0x01
	TypeClipImg  byte = 0x02
	TypeFileMeta byte = 0x03
	TypeFileData byte = 0x04
	TypePing     byte = 0x05
)

var (
	ErrInvalidMagic   = errors.New("airbridge: invalid frame magic")
	ErrFrameTooLarge  = errors.New("airbridge: frame payload exceeds limit")
	ErrTruncatedFrame = errors.New("airbridge: truncated frame")
	ErrEmptySecret    = errors.New("airbridge: pairing secret must not be empty")
)

// DeriveRoomKey derives a 256-bit AES-GCM key from the user's pairing secret using HKDF-Extract/Expand.
func DeriveRoomKey(secret string) ([32]byte, error) {
	var out [32]byte
	if len(secret) == 0 {
		return out, ErrEmptySecret
	}
	prkMac := hmac.New(sha256.New, []byte("airbridge-salt-v1"))
	prkMac.Write([]byte(secret))
	prk := prkMac.Sum(nil)

	expandMac := hmac.New(sha256.New, prk)
	expandMac.Write([]byte("airbridge-aes256gcm-key-v1"))
	expandMac.Write([]byte{0x01})
	copy(out[:], expandMac.Sum(nil))
	return out, nil
}

// RoomHashHex computes the zero-knowledge SHA-256 room identifier safe for relay lookup.
func RoomHashHex(secret string) string {
	sum := sha256.Sum256([]byte("airbridge-room-v1:" + secret))
	return hex.EncodeToString(sum[:])
}

// SealFrame encrypts plaintext into a framed AirBridge binary packet.
func SealFrame(key [32]byte, frameType byte, plaintext []byte) ([]byte, error) {
	if len(plaintext) > MaxFramePayload-16 {
		return nil, ErrFrameTooLarge
	}
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonce := make([]byte, NonceSize)
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}

	ciphertext := gcm.Seal(nil, nonce, plaintext, []byte{frameType})
	frame := make([]byte, HeaderSize+len(ciphertext))
	copy(frame[0:4], FrameMagic)
	frame[4] = frameType
	copy(frame[5:5+NonceSize], nonce)
	binary.BigEndian.PutUint32(frame[5+NonceSize:HeaderSize], uint32(len(ciphertext)))
	copy(frame[HeaderSize:], ciphertext)
	return frame, nil
}

// OpenFrame validates, authenticates, and decrypts a framed AirBridge packet.
func OpenFrame(key [32]byte, frame []byte) (byte, []byte, error) {
	if len(frame) < HeaderSize {
		return 0, nil, ErrTruncatedFrame
	}
	if string(frame[0:4]) != FrameMagic {
		return 0, nil, ErrInvalidMagic
	}
	frameType := frame[4]
	nonce := frame[5 : 5+NonceSize]
	payloadLen := binary.BigEndian.Uint32(frame[5+NonceSize : HeaderSize])
	if payloadLen > MaxFramePayload {
		return 0, nil, ErrFrameTooLarge
	}
	if len(frame) != HeaderSize+int(payloadLen) {
		return 0, nil, ErrTruncatedFrame
	}

	block, err := aes.NewCipher(key[:])
	if err != nil {
		return 0, nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return 0, nil, err
	}
	plaintext, err := gcm.Open(nil, nonce, frame[HeaderSize:], []byte{frameType})
	if err != nil {
		return 0, nil, err
	}
	return frameType, plaintext, nil
}
