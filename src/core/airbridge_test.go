package core_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/codenitinsingh/airbridge/src/core/api"
	"github.com/codenitinsingh/airbridge/src/core/clipboard"
	abcrypto "github.com/codenitinsingh/airbridge/src/core/crypto"
	"github.com/codenitinsingh/airbridge/src/core/discovery"
	absec "github.com/codenitinsingh/airbridge/src/core/security"
	"github.com/codenitinsingh/airbridge/src/core/transfer"
)

func TestCryptoRoundTripAndTamperDetection(t *testing.T) {
	key, err := abcrypto.DeriveRoomKey("super-secret-room-42")
	if err != nil {
		t.Fatalf("DeriveRoomKey failed: %v", err)
	}
	msg := []byte("AirBridge clipboard payload: https://airbridge.vercel.app")
	frame, err := abcrypto.SealFrame(key, abcrypto.TypeClipText, msg)
	if err != nil {
		t.Fatalf("SealFrame failed: %v", err)
	}
	ftype, plain, err := abcrypto.OpenFrame(key, frame)
	if err != nil {
		t.Fatalf("OpenFrame failed: %v", err)
	}
	if ftype != abcrypto.TypeClipText || !bytes.Equal(plain, msg) {
		t.Fatalf("unexpected decrypted payload: type=%d plain=%q", ftype, plain)
	}

	// Flip one ciphertext byte and verify GCM rejects it
	tampered := append([]byte(nil), frame...)
	tampered[len(tampered)-1] ^= 0xFF
	if _, _, err := abcrypto.OpenFrame(key, tampered); err == nil {
		t.Fatal("expected tampered frame to fail authentication")
	}
}

func TestPathJailBlocksTraversal(t *testing.T) {
	base := t.TempDir()
	evil := []string{"../../Windows/System32/cmd.exe", "../secret.txt", "..\\..\\boot.ini", "sub/../../evil", ""}
	for _, name := range evil {
		res, err := absec.SafeJoin(base, name)
		if name == "" {
			if err == nil {
				t.Fatalf("expected error for empty filename")
			}
			continue
		}
		if err == nil {
			rel, _ := filepath.Rel(base, res)
			if strings.HasPrefix(rel, "..") || filepath.IsAbs(rel) {
				t.Fatalf("path escaped jail: %s -> %s", name, res)
			}
		}
	}

	good, err := absec.SafeJoin(base, "screenshot_2026.png")
	if err != nil {
		t.Fatalf("expected safe filename to pass: %v", err)
	}
	if filepath.Dir(good) != base {
		t.Fatalf("unexpected directory: %s", good)
	}
}

func TestLoopbackEncryptedFileTransfer(t *testing.T) {
	key, _ := abcrypto.DeriveRoomKey("transfer-test-key")
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen failed: %v", err)
	}
	defer ln.Close()

	data := []byte("PNG_BINARY_MOCK_SCREENSHOT_PAYLOAD")
	sum := sha256.Sum256(data)
	meta := transfer.FileMeta{Name: "capture.png", Size: int64(len(data)), SHA256: hex.EncodeToString(sum[:])}
	destDir := t.TempDir()

	done := make(chan error, 1)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			done <- err
			return
		}
		defer conn.Close()
		_, mBytes, err := transfer.ReadEncryptedFrame(conn, key)
		if err != nil {
			done <- err
			return
		}
		var rxMeta transfer.FileMeta
		if err := json.Unmarshal(mBytes, &rxMeta); err != nil {
			done <- err
			return
		}
		_, fBytes, err := transfer.ReadEncryptedFrame(conn, key)
		if err != nil {
			done <- err
			return
		}
		_, err = transfer.SaveReceivedFile(destDir, rxMeta, fBytes)
		done <- err
	}()

	client, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatalf("dial failed: %v", err)
	}
	defer client.Close()

	metaBytes, _ := transfer.EncodeMeta(meta)
	if err := transfer.WriteEncryptedFrame(client, key, abcrypto.TypeFileMeta, metaBytes); err != nil {
		t.Fatalf("send meta failed: %v", err)
	}
	if err := transfer.WriteEncryptedFrame(client, key, abcrypto.TypeFileData, data); err != nil {
		t.Fatalf("send data failed: %v", err)
	}
	if err := <-done; err != nil {
		t.Fatalf("server transfer failed: %v", err)
	}
}

func TestClipboardGuardAndControlAPI(t *testing.T) {
	var g clipboard.Guard
	g.MarkApplied("hello")
	if g.ShouldBroadcast("hello") {
		t.Fatal("expected loop guard to suppress echoed clipboard value")
	}
	if !g.ShouldBroadcast("world") {
		t.Fatal("expected new clipboard value to broadcast")
	}

	srv := &api.Server{DeviceName: "Test-PC", Registry: discovery.NewRegistry()}
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d", rec.Code)
	}
}

func TestLoopbackEncryptedImageTransfer(t *testing.T) {
	key, _ := abcrypto.DeriveRoomKey("image-test-key")
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen failed: %v", err)
	}
	defer ln.Close()

	// Minimal valid 1x1 PNG bytes
	pngPayload := []byte{
		0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A,
		0x00, 0x00, 0x00, 0x0D, 0x49, 0x48, 0x44, 0x52,
		0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
		0x08, 0x06, 0x00, 0x00, 0x00, 0x1F, 0x15, 0xC4,
		0x89, 0x00, 0x00, 0x00, 0x0A, 0x49, 0x44, 0x41,
		0x54, 0x78, 0x9C, 0x63, 0x00, 0x01, 0x00, 0x00,
		0x05, 0x00, 0x01, 0x0D, 0x0A, 0x2D, 0xB4, 0x00,
		0x00, 0x00, 0x00, 0x49, 0x45, 0x4E, 0x44, 0xAE,
		0x42, 0x60, 0x82,
	}
	destDir := t.TempDir()
	done := make(chan error, 1)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			done <- err
			return
		}
		defer conn.Close()
		ftype, rxImg, err := transfer.ReadEncryptedFrame(conn, key)
		if err != nil {
			done <- err
			return
		}
		if ftype != abcrypto.TypeClipImg {
			done <- os.ErrInvalid
			return
		}
		_, err = transfer.SaveReceivedFile(destDir, transfer.FileMeta{Name: "smoke_shot.png"}, rxImg)
		done <- err
	}()

	client, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatalf("dial failed: %v", err)
	}
	defer client.Close()
	if err := transfer.WriteEncryptedFrame(client, key, abcrypto.TypeClipImg, pngPayload); err != nil {
		t.Fatalf("write image frame failed: %v", err)
	}
	if err := <-done; err != nil {
		t.Fatalf("image transfer failed: %v", err)
	}
}
