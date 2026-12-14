package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/codenitinsingh/airbridge/src/core/api"
	"github.com/codenitinsingh/airbridge/src/core/clipboard"
	abcrypto "github.com/codenitinsingh/airbridge/src/core/crypto"
	"github.com/codenitinsingh/airbridge/src/core/discovery"
	"github.com/codenitinsingh/airbridge/src/core/transfer"
	"github.com/codenitinsingh/airbridge/src/core/tray"
)

func envOr(k, fallback string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return fallback
}

func broadcastFrame(reg *discovery.Registry, key [32]byte, frameType byte, payload []byte) {
	for _, peer := range reg.List() {
		if peer.Addr == "" || peer.Port == 0 {
			continue
		}
		conn, err := net.DialTimeout("tcp", fmt.Sprintf("%s:%d", peer.Addr, peer.Port), 3*time.Second)
		if err != nil {
			continue
		}
		_ = transfer.WriteEncryptedFrame(conn, key, frameType, payload)
		_ = conn.Close()
	}
}

func main() {
	deviceName := envOr("AIRBRIDGE_DEVICE_NAME", "Windows-PC")
	lanPortStr := envOr("AIRBRIDGE_LAN_PORT", "47777")
	lanPort, _ := strconv.Atoi(lanPortStr)
	if lanPort == 0 {
		lanPort = 47777
	}
	lanAddr := "0.0.0.0:" + lanPortStr
	controlAddr := "127.0.0.1:" + envOr("AIRBRIDGE_CONTROL_PORT", "47778")
	secret := envOr("AIRBRIDGE_PAIRING_SECRET", "airbridge-local-dev-secret")

	home, _ := os.UserHomeDir()
	downloadDir := envOr("AIRBRIDGE_DOWNLOAD_DIR", filepath.Join(home, "Downloads", "AirBridge"))

	key, err := abcrypto.DeriveRoomKey(secret)
	if err != nil {
		log.Fatalf("key derivation failed: %v", err)
	}
	roomHash := abcrypto.RoomHashHex(secret)

	reg := discovery.NewRegistry()
	guard := &clipboard.Guard{}
	stop := make(chan struct{})

	srv := &api.Server{
		DeviceName: deviceName,
		LANPort:    lanPort,
		Registry:   reg,
		OnSendText: func(text string) error {
			broadcastFrame(reg, key, abcrypto.TypeClipText, []byte(text))
			return nil
		},
	}

	// 1. Bind encrypted LAN TCP listener on 0.0.0.0 (all interfaces)
	ln, err := net.Listen("tcp4", lanAddr)
	if err != nil {
		log.Fatalf("lan listen failed: %v", err)
	}
	defer ln.Close()
	log.Printf("AirBridge LAN listener bound to %s | Local IPs: %v", lanAddr, discovery.LocalIPv4s())

	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				var pendingMeta *transfer.FileMeta
				for {
					ftype, payload, err := transfer.ReadEncryptedFrame(c, key)
					if err != nil {
						return
					}
					switch ftype {
					case abcrypto.TypeClipText:
						txt := string(payload)
						guard.MarkApplied(txt)
						_ = clipboard.WriteText(txt)
						srv.AddEvent(api.SyncEvent{Direction: "inbound", Type: "clip_text", Preview: txt})
						tray.Notify("AirBridge — Clipboard Received", txt)
					case abcrypto.TypeClipImg:
						guard.MarkAppliedImage(payload)
						_ = clipboard.WriteImagePNG(payload)
						if normalized, err := clipboard.ReadImagePNG(); err == nil && len(normalized) > 0 {
							guard.MarkAppliedImage(normalized)
						}
						sum := sha256.Sum256(payload)
						meta := transfer.FileMeta{
							Name:   fmt.Sprintf("screenshot_%d.png", time.Now().UnixMilli()),
							Size:   int64(len(payload)),
							SHA256: hex.EncodeToString(sum[:]),
						}
						if saved, err := transfer.SaveReceivedFile(downloadDir, meta, payload); err == nil {
							srv.AddEvent(api.SyncEvent{Direction: "inbound", Type: "clip_image", Preview: filepath.Base(saved)})
							tray.Notify("AirBridge — Screenshot Received", "Copied to clipboard & saved "+filepath.Base(saved))
						}
					case abcrypto.TypeFileMeta:
						var m transfer.FileMeta
						if json.Unmarshal(payload, &m) == nil {
							pendingMeta = &m
						}
					case abcrypto.TypeFileData:
						if pendingMeta != nil {
							if saved, err := transfer.SaveReceivedFile(downloadDir, *pendingMeta, payload); err == nil {
								srv.AddEvent(api.SyncEvent{Direction: "inbound", Type: "file", Preview: filepath.Base(saved)})
								tray.Notify("AirBridge — File Saved", filepath.Base(saved)+" saved to Downloads\\AirBridge")
							}
							pendingMeta = nil
						}
					}
				}
			}(conn)
		}
	}()

	// 2. Start LAN multicast + UDP broadcast beacon & active discover responder
	selfBeacon := discovery.PeerBeacon{
		DeviceName: deviceName,
		Platform:   "windows",
		Port:       lanPort,
		RoomHash:   roomHash,
	}
	go discovery.StartBeacon(stop, selfBeacon)
	go discovery.StartListener(stop, selfBeacon, reg)

	// 3. Start Win32 clipboard watcher (Text + Screenshot/Image)
	go clipboard.Watch(stop, guard,
		func(txt string) {
			broadcastFrame(reg, key, abcrypto.TypeClipText, []byte(txt))
			srv.AddEvent(api.SyncEvent{Direction: "outbound", Type: "clip_text", Preview: txt})
		},
		func(pngBytes []byte) {
			broadcastFrame(reg, key, abcrypto.TypeClipImg, pngBytes)
			srv.AddEvent(api.SyncEvent{Direction: "outbound", Type: "clip_image", Preview: fmt.Sprintf("%d bytes PNG", len(pngBytes))})
		},
	)

	// 4. Start loopback-only control API & Tray Glassmorphism UI
	go func() {
		log.Printf("AirBridge control API listening on http://%s", controlAddr)
		if err := http.ListenAndServe(controlAddr, srv.Handler()); err != nil {
			log.Printf("control api stopped: %v", err)
		}
	}()

	// 5. Run native Win32 system tray
	tray.Run(stop, func() {
		log.Printf("AirBridge active | IPs=%v | peers=%d", discovery.LocalIPv4s(), len(reg.List()))
	})
}
